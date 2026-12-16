import subprocess, os, base64, time, pathlib
def run(action, expected, data=b''):
    p=subprocess.run(['dist/VelaEngine.exe',action],input=data,timeout=35)
    if p.returncode!=expected: raise AssertionError((action,p.returncode,expected))
key=lambda:base64.b64encode(os.urandom(32)).decode()
profile=f'''[Interface]
PrivateKey = {key()}
Address = 192.0.2.3/32
Jc = 4
Jmin = 15
Jmax = 80
[Peer]
PublicKey = {key()}
AllowedIPs = 192.0.2.4/32
Endpoint = 127.0.0.1:51855
'''.encode()
run('status',0)
try:
    run('import',20,b'invalid')
    run('import',1,profile)
    path=pathlib.Path(os.environ['ProgramFiles'])/'VelaRouteAWG'/'VelaRouteAWG.conf.dpapi'
    assert profile.splitlines()[1].split(b' = ')[1] not in path.read_bytes()
    run('start',2)
    time.sleep(2)
    run('status',2)
    run('forget',17)
finally:
    run('stop',0)
    run('forget',0)
run('status',0)
print('Profile protection, service start, TUN and stop OK')
