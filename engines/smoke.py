"""Exercise the actual Win32 client. Never print the generated URI or credentials."""
import base64, ctypes as c, secrets, socket, subprocess, time, uuid
from ctypes import wintypes as w

u=c.WinDLL("user32")
u.FindWindowW.restype=w.HWND
u.GetDlgItem.argtypes=[w.HWND,c.c_int]
u.GetDlgItem.restype=w.HWND
u.SendMessageW.argtypes=[w.HWND,w.UINT,w.WPARAM,w.LPARAM]
u.GetWindowThreadProcessId.argtypes=[w.HWND,c.POINTER(w.DWORD)]
def wait_for(fn):
    for _ in range(120):
        if fn(): return
        time.sleep(.1)
    raise RuntimeError("timeout")
def listen(p):
    try:
        with socket.create_connection(("127.0.0.1",p),.25): return True
    except OSError: return False
def exchange(p,data):
    with socket.create_connection(("127.0.0.1",p),3) as s:
        s.sendall(data)
        return s.recv(512)
def verify():
    wait_for(lambda:u.FindWindowW("VelaRouteNative",None))
    h=u.FindWindowW("VelaRouteNative",None)
    pid=w.DWORD()
    u.GetWindowThreadProcessId(h,c.byref(pid))
    assert pid.value==proc.pid
    def send(i,msg,n=0,b=None):
        return u.SendMessageW(u.GetDlgItem(h,i),msg,n,c.addressof(b) if b is not None else 0)
    key=base64.urlsafe_b64encode(secrets.token_bytes(32)).rstrip(b'=').decode()
    uri=c.create_unicode_buffer(f'vless://{uuid.uuid4()}@example.com:443?security=reality&type=tcp&flow=xtls-rprx-vision&pbk={key}&sni=example.com&sid=0123')
    assert send(100,12,0,uri)
    send(101,245)
    wait_for(lambda:listen(10808) and listen(10809))
    assert exchange(10808,b'\x05\x01\x00')==b'\x05\xff'
    assert b'407' in exchange(10809,b'CONNECT example.com:443 HTTP/1.1\r\nHost: example.com:443\r\n\r\n').splitlines()[0]
    password=c.create_unicode_buffer(128)
    assert send(104,13,128,password)==40
    with socket.create_connection(("127.0.0.1",10808),3) as s:
        s.sendall(b'\x05\x01\x02')
        assert s.recv(2)==b'\x05\x02'
        s.sendall(b'\x01\x04vela\x28'+password.value.encode())
        assert s.recv(2)==b'\x01\x00'
    print('Proxy authentication passed')

assert not listen(10808) and not listen(10809)
proc=subprocess.Popen(['dist/VelaRoute.exe'])
try:
    verify()
finally:
    proc.kill()
    proc.wait(5)
    wait_for(lambda:not listen(10808) and not listen(10809))
    assert "xray.exe" not in subprocess.check_output(['tasklist','/FI','IMAGENAME eq xray.exe']).decode(errors='ignore').lower()
    print('Job cleanup passed')
