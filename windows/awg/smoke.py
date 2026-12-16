import subprocess, os, base64, time, pathlib
def run(action, expected, data=b''):
    p=subprocess.run(['dist/VelaEngine.exe',action],input=data,timeout=35)
    if p.returncode!=expected: raise AssertionError((action,p.returncode,expected))
import socket
peer=subprocess.Popen([os.path.abspath('peer.exe')],stdout=subprocess.PIPE)
priv,pub=peer.stdout.readline().decode().strip().split()
profile=f'''[Interface]
PrivateKey = {priv}
Address = 192.0.2.3/32
Jc = 4
Jmin = 15
Jmax = 80
S1 = 15
S2 = 18
H1 = 123456
H2 = 67543
H3 = 123123
H4 = 32345
[Peer]
PublicKey = {pub}
AllowedIPs = 192.0.2.4/32
Endpoint = {socket.gethostbyname(socket.gethostname())}:51855
'''.encode()
run('status',0)
try:
    run('import',20,b'invalid')
    run('import',1,profile)
    path=pathlib.Path(os.environ['ProgramFiles'])/'VelaRouteAWG'/'VelaRouteAWG.conf.dpapi'
    assert profile.splitlines()[1].split(b' = ')[1] not in path.read_bytes()
    try: run('start',2)
    except AssertionError:
        # Only synthetic CI data. Report startup milestones, never configuration.
        log=path.parent/'log.bin'
        if log.exists():
            raw=log.read_bytes()
            for word in [b'Starting',b'Resolving DNS',b'Creating Wintun',b'Using Wintun',b'Dropping privileges',b'Setting interface',b'Bringing peers',b'Listening for UAPI',b'Startup complete',b'panic',b'Access is denied',b'not found',b'Unable to load configuration']:
                if word in raw: print(word)
        raise
    time.sleep(2)
    run('status',2)
    run('forget',17)
    with socket.socket(socket.AF_INET,socket.SOCK_DGRAM) as sock:
        sock.settimeout(2)
        sock.bind(('192.0.2.3',0))
        for _ in range(5):
            sock.sendto(b'VelaRoute-echo',('192.0.2.4',45001))
            try:
                if sock.recvfrom(1024)==(b'VelaRoute-echo',('192.0.2.4',45001)): break
            except TimeoutError: pass
        else: raise AssertionError('No encrypted roundtrip')
        run('status',4)
        print('Encrypted AmneziaWG roundtrip OK')
finally:
    peer.kill()
    peer.wait()
    run('stop',0)
    run('forget',0)
run('status',0)
print('Profile protection, service start, TUN and stop OK')
