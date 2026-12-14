import ctypes, pathlib, socket, subprocess, time, secrets, base64, json
from uuid import uuid4

root = pathlib.Path('dist').resolve()
dll = ctypes.CDLL(str(root / 'vr_core.dll'))
dll.vr_config.argtypes = [ctypes.c_char_p, ctypes.c_ushort]
dll.vr_config.restype = ctypes.c_void_p
dll.vr_free.argtypes = [ctypes.c_void_p]
dll.vr_free.restype = None
key = base64.urlsafe_b64encode(secrets.token_bytes(32)).rstrip(b'=').decode()
uri = f'vless://{uuid4()}@example.com:443?security=reality&type=tcp&flow=xtls-rprx-vision&pbk={key}&sni=example.com&sid=0123'
ptr = dll.vr_config(uri.encode(),10808)
assert ptr
try:
    config = ctypes.string_at(ptr)
finally:
    dll.vr_free(ptr)
assert all(i['listen']=='127.0.0.1' for i in json.loads(config)['inbounds'])
with subprocess.Popen([str(root/'xray.exe'),'run','-c','stdin:'],stdin=subprocess.PIPE,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL) as p:
    try:
        p.stdin.write(config)
        p.stdin.close()
        for attempt in range(60):
            assert p.poll() is None, 'Xray exited before proxy became ready'
            try:
                with socket.create_connection(('127.0.0.1',10808),1) as sock:
                    sock.sendall(bytes([5,1,0]))
                    assert sock.recv(2)==bytes([5,0])
                with socket.create_connection(('127.0.0.1',10809),1):
                    pass
                break
            except ConnectionRefusedError:
                time.sleep(.1)
        else:
            raise TimeoutError('Proxy ports did not open')
    finally:
        if p.poll() is None:
            p.kill()
        p.wait(timeout=5)
print('Rust ABI, Xray startup, SOCKS5 negotiation and HTTP listener passed')
