import re, subprocess, os, base64, time, pathlib
def sample_service(label, duration=1500):
    # Process CPU time over one quiet interval. One full logical core is 100%.
    script = r"""
    $ErrorActionPreference='Stop'
    $p = Get-Process -Name VelaService -ErrorAction Stop
    if (@($p).Count -ne 1) {throw 'Expected one VPN service'}
    $start = $p.TotalProcessorTime.TotalMilliseconds
    $clock = [Diagnostics.Stopwatch]::StartNew()
    Start-Sleep -Milliseconds SAMPLE_DURATION
    $p.Refresh()
    $cpu = $p.TotalProcessorTime.TotalMilliseconds - $start
    $ms = $clock.ElapsedMilliseconds
    Write-Output "window_ms=$ms cpu_ms=$cpu rss_kib=$([int]($p.WorkingSet64/1024)) private_kib=$([int]($p.PrivateMemorySize64/1024))"
    """
    script=script.replace('SAMPLE_DURATION',str(duration))
    print("Service sample",label,subprocess.check_output(['pwsh','-NoProfile','-Command',script],text=True).strip(),flush=True)

def run(action, expected, data=b''):
    before=time.perf_counter()
    p=subprocess.run(['dist/VelaEngine.exe',action],input=data,timeout=35,env=dict(os.environ,VELA_CI_TIMING="1"))
    if action in ('start','stop'): print("Engine timing", action, round((time.perf_counter()-before)*1000), "ms", flush=True)
    if p.returncode!=expected: raise AssertionError((action,p.returncode,expected))
import socket
from test_service import hosted_windows, crash_test_service

def check_exchange(sock):
    begin=time.monotonic()
    sock.settimeout(2)
    for _ in range(60):
        try:
            sock.bind(('192.0.2.3',0))
            break
        except OSError as e:
            if e.winerror!=10049: raise
            time.sleep(.25)
    else:
        run('status',2)
        raise AssertionError('No Wintun IPv4 address after 15s')
    for _ in range(5):
        sock.sendto(b'VelaRoute-echo',('192.0.2.4',45001))
        try:
            if sock.recvfrom(1024)==(b'VelaRoute-echo',('192.0.2.4',45001)): break
        except TimeoutError: pass
    else: raise AssertionError('No encrypted roundtrip')
    print("Encrypted exchange after start ms",round(1000*(time.monotonic()-begin)),flush=True)
    run('status',4)

peer=subprocess.Popen([os.path.abspath('peer.exe')],stdout=subprocess.PIPE)
port,priv,pub,protection=peer.stdout.readline().decode().strip().split()
profile=f'''[Interface]
PrivateKey = {priv}
Address = 192.0.2.3/32
Jc = 4
Jmin = 15
Jmax = 80
S1 = 15
S2 = 18
S3 = 53
S4 = 24
I1 = <r 119>
HeaderProtectionKey = {protection}
ContentPaddingAddition = 24-37
RekeyAfterTime = 107-134
RekeyTimeout = 5-6
RejectAfterTime = 173-211
KeepaliveTimeout = 9-12
MaxHandshakeAttempts = 19-25
RandomTrailers = on
DisableCookies = on
H1 = 123456
H2 = 67543
H3 = 123123
H4 = 32345
[Peer]
PublicKey = {pub}
AllowedIPs = 192.0.2.4/32
Endpoint = {socket.gethostbyname(socket.gethostname())}:{port}
'''.encode()
run('status',0)
# Explicit provider keeps local CI independent of public resolvers.
run('dns-2',95)
try:
    run('import',20,b'invalid')
    run('link',1,b'\nvpn://'+base64.urlsafe_b64encode(profile).rstrip(b'='))
    path=pathlib.Path(os.environ['ProgramFiles'])/'VelaRouteAWG'/'VelaRouteAWG.conf.dpapi'
    assert profile.splitlines()[1].split(b' = ')[1] not in path.read_bytes()
    try: run('start',2)
    except AssertionError:
        subprocess.run(["pwsh","-NoProfile","-Command","Get-NetAdapter | Where-Object InterfaceDescription -Match 'Wintun|WireGuard|Amnezia' | Select-Object Name,Status,InterfaceDescription; Get-NetIPAddress -IPAddress 192.0.2.3 -ErrorAction SilentlyContinue | Select-Object InterfaceAlias,AddressState"])
        # Only synthetic CI data. Report startup milestones, never configuration.
        log=path.parent/'log.bin'
        if log.exists():
            raw=log.read_bytes()
            for word in [b'Starting',b'Resolving DNS',b'Creating Wintun',b'Using Wintun',b'Dropping privileges',b'Setting interface',b'Bringing peers',b'Listening for UAPI',b'Startup complete',b'panic',b'Access is denied',b'not found',b'Unable to load configuration']:
                if word in raw: print(word)
        raise
    # The local peer can already have completed its handshake by the first poll.
    initial=subprocess.run(['dist/VelaEngine.exe','status'],timeout=10).returncode
    if initial not in (2,4): raise AssertionError(('initial status',initial))
    print('Initial active status',initial,flush=True)
    run('dns-1',17)
    run('update-hy',17)
    run('update-awg',17)
    run('forget',17)
    with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as sock:
        check_exchange(sock)
        print('Encrypted AmneziaWG roundtrip OK')
        sample_service('AWG')
        # Keep a bounded, low-rate encrypted round trip active during sampling.
        import concurrent.futures
        with concurrent.futures.ThreadPoolExecutor(max_workers=1) as pool:
            measurement=pool.submit(sample_service,'AWG-load',180000)
            begin=time.monotonic()
            count=0
            while time.monotonic()-begin<185:
                sock.sendto(b'VelaRoute-echo',('192.0.2.4',45001))
                if sock.recvfrom(1024)!=(b'VelaRoute-echo',('192.0.2.4',45001)):
                    raise AssertionError('bad encrypted reply')
                count+=1
                time.sleep(.01)
            measurement.result()
            print('AWG sustained replies', count, 'elapsed_s', round(time.monotonic()-begin,1))
        run('status',4)
    if hosted_windows():
        saved=path.read_bytes()
        print('Normal restart after sustained encrypted traffic',flush=True)
        run('stop',0)
        run('start',2)
        with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as normal:
            check_exchange(normal)
        print('Crash recovery after encrypted traffic',flush=True)
        crash_test_service()
        run('status',1)
        run('recover',24,b'wrong-profile')
        run('status',1)
        if path.read_bytes()!=saved: raise AssertionError('Profile changed after service crash')
        run('start',2)
        with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as fresh:
            check_exchange(fresh)
        print('AWG service crash: offline detected, profile preserved, explicit restart and encrypted echo OK',flush=True)
        print('Normal restart after recovered encrypted traffic',flush=True)
        run('stop',0)
        run('start',2)
        with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as again:
            check_exchange(again)
finally:
    if (path.parent/'log.bin').exists():
        data=(path.parent/'log.bin').read_bytes()
        print('Wintun timings ms', [int(v) for v in re.findall(rb'Wintun creation ms=(\d+)',data)])
        for word in [b'Setting device v4 addresses',b'Startup complete',b'Shutting down',b'handshake initiation',b'handshake response',b'Invalid handshake',b'Failed to send',b'No route']:
            if word in data: print('Milestone',word)
    peer.kill()
    peer.wait()
    run('stop',0)
    run('forget',0)
run('status',0)
def rows(action):
    return [s.split('\t') for s in subprocess.check_output(['dist/VelaEngine.exe',action]).decode().splitlines()]
local=profile.replace(profile.split(b'Endpoint = ')[1],b'127.0.0.1:51855\n')
run('import',1,local)
first=rows('list')[0][0]
run('guard-toggle',99)
try:
    run('start',97)
    run('status',1)
    assert rows('list')[0][0]==first
finally:
    run('guard-toggle',99)
print('Kill Switch rejected partial routes and preserved the profile')
for _ in range(3):
    run('start',2)
    run('stop',0)
run('recover',1,first.encode())
run('status',1)
print("Three rapid start-stop cycles OK")
if hosted_windows():
    # Compare identical endpoints, isolating forced exit from profile changes.
    for forced in (False,True):
        print('Restart sequence forced=',forced,flush=True)
        run('start',2)
        if forced:
            crash_test_service()
        else:
            run('stop',0)
        run('start',2)
        run('stop',0)
        run('start',2)
        run('stop',0)
    print("Wintun retry count", (path.parent/'log.bin').read_bytes().count(b'Retrying Wintun creation'))
print('Wintun timings ms', [int(v) for v in re.findall(rb'Wintun creation ms=(\d+)',(path.parent/'log.bin').read_bytes())])
run('link',26,b'\nhttp://example.com/blocked')
assert rows('list')[0][0]==first
run('add',1,'Тест 2\n'.encode()+local)
pair=rows('ping')
assert len(pair)==2 and pair[0][1]=='Тест 2' and all(v[2].endswith(' мс') for v in pair)
run('select',1,first.encode())
assert rows('list')[0][0]==first
run('add',20,b'invalid\ninvalid')
assert len(rows('list'))==2
run('forget',1)
assert rows('list')[0][1]=='Тест 2'
run('forget',0)
assert not rows('list')
print("Profile migration, selection, ping and deletion OK")
print('Profile protection, service start, TUN and stop OK')


secret=os.urandom(18).hex()
run('link',71,b'\nhy2://local@127.0.0.1?insecure=1')
run('link',1,('\nhy2://'+secret+'@127.0.0.1:443?sni=example.org#Local').encode())
assert rows('list')[0][1:] == ['Local','','true','127.0.0.1'] and secret.encode() not in path.read_bytes()
old_id=rows('list')[0][0]
run('rename',1,(old_id+'\nLab #2').encode())
assert rows('list')[0][1]=='Lab #2'
run('rename',24,(old_id+'\nStale').encode())
print('Profile rename and stale selection OK')
try:
    run('start',5)
    for _ in range(24):
        state=subprocess.run(['dist/VelaEngine.exe','status'],timeout=10).returncode
        if state==7: break
        assert state==5, state
        time.sleep(.5)
    assert state==7, 'unreachable server was not detected'
    sample_service('HY2-unreachable')
    print('HY2 negative connectivity check OK')
    run('dns-3',17)
    assert subprocess.check_output(['dist/VelaEngine.exe','settings']).split()[3]==b'2'
    subprocess.run(['pwsh','-NoProfile','-Command',"$d=(Get-DnsClientServerAddress -InterfaceAlias VelaRouteHY2 -AddressFamily IPv4).ServerAddresses; $v6=(Get-DnsClientServerAddress -InterfaceAlias VelaRouteHY2 -AddressFamily IPv6).ServerAddresses; if ($v6 -notcontains '2620:fe::fe') {throw 'IPv6 DNS'}; if ($d -notcontains '9.9.9.9') {throw 'Wrong Hysteria resolver'}"],check=True)
finally:
    try: run('stop',0)
    except AssertionError:
        subprocess.run(["pwsh","-NoProfile","-Command","Get-Service '*VelaRouteAWG' | Select-Object Name,Status; Get-NetAdapter -IncludeHidden | Where-Object Name -eq VelaRouteHY2 | Select-Object Name,Status"])
        raise
run('forget',0)
run('dns-0',95)
print("Hysteria 2 Windows service and TUN start/stop OK")
