"""Verify Win32 control states without a real profile."""
import ctypes as c
from ctypes import wintypes as w
import time,sys
u=c.WinDLL('user32')
u.GetDlgItem.argtypes=[w.HWND,c.c_int]
u.GetDlgItem.restype=w.HWND
u.SendMessageW.argtypes=[w.HWND,w.UINT,w.WPARAM,w.LPARAM]
u.IsWindowEnabled.argtypes=[w.HWND]
u.SetWindowTextW.argtypes=[w.HWND,w.LPCWSTR]
def control(n):
    v=u.GetDlgItem(int(sys.argv[1]),n)
    assert v
    return v
def text(n):
    buf=c.create_unicode_buffer(512)
    u.SendMessageW(control(n),13,len(buf),c.addressof(buf))
    return buf.value
assert u.IsWindowEnabled(control(1)) and not u.IsWindowEnabled(control(4))
assert "Добавьте" in text(11)
for char in "vpn://invalid":
    u.SendMessageW(control(2),258,ord(char),0)
u.SendMessageW(int(sys.argv[1]),273,3,control(3))
for _ in range(60):
    if "(20)" in text(12): break
    time.sleep(.1)
print('UI result',ascii(text(11)),ascii(text(12)),u.SendMessageW(control(2),14,0,0))
assert "(20)" in text(12) and not u.SendMessageW(control(2),14,0,0)
print("Win32 import error and field clearing OK")

import subprocess,base64,json,os,zlib,struct
h=int(sys.argv[1])
def wait(predicate):
    for _ in range(350):
        if predicate(): return
        time.sleep(.1)
    print('Window diagnostics',u.SendMessageW(control(9),395,0,0),u.SendMessageW(control(2),14,0,0),ascii(text(4)),ascii(text(11)),ascii(text(12)),u.IsWindowEnabled(control(4)))
    raise AssertionError('Window did not reach expected state')
def command(n):
    u.SendMessageW(h,273,n,control(n))
def typechars(n,s):
    for char in s:
        u.SendMessageW(control(n),258,ord(char),0)
def count():
    return u.SendMessageW(control(9),395,0,0)
wait(lambda:u.IsWindowEnabled(control(3)))
assert not u.GetDlgItem(h,8)
def paste(s,button):
    # Synthetic data only on the disposable GitHub runner.
    k=c.WinDLL('kernel32')
    k.GlobalAlloc.restype=k.GlobalLock.restype=u.SetClipboardData.restype=c.c_void_p
    data=(s+'\0').encode('utf-16le')
    mem=c.c_void_p(k.GlobalAlloc(2,len(data)))
    c.memmove(k.GlobalLock(mem),data,len(data))
    k.GlobalUnlock(mem)
    wait(lambda:u.OpenClipboard(w.HWND(h)))
    try:
        assert u.EmptyClipboard() and u.SetClipboardData(13,mem)
    finally:
        u.CloseClipboard()
    if button:
        command(17)
        return
    else: u.SendMessageW(control(2),0x302,0,0)
    assert u.SendMessageW(control(2),14,0,0)==len(s.replace("\r\n","\n"))
for i,title in enumerate(["Москва","Стокгольм","Нидерланды"]):
    key=lambda:base64.b64encode(os.urandom(32)).decode()
    profile=f"[Interface]\nPrivateKey = {key()}\nAddress = 192.0.2.3/32\n[Peer]\nPublicKey = {key()}\nAllowedIPs = 192.0.2.4/32\nEndpoint = 127.0.0.1:{45101+i}\n"
    export={"userName":title,"containers":[{"container":"amnezia-awg","awg":{"last_config":{"config":profile}}}]}
    native=profile.replace('[Peer]','# '+title+'\n[Peer]')
    if i==0: paste(native.replace('\n','\r\n'),True)
    elif i==1: paste('vpn://'+base64.urlsafe_b64encode(native.encode()).decode(),False)
    else: paste("vpn://"+base64.urlsafe_b64encode(json.dumps(export).encode()).decode(),True)
    print('Adding profile',i+1)
    if i==1: command(3)
    wait(lambda:count()==i+1 and u.IsWindowEnabled(control(4)))
    assert subprocess.check_output(['dist/VelaEngine.exe','list']).decode().splitlines()[0].split('\t')[1]==title
assert not u.GetDlgItem(h,5)
for cycle in range(2):
    print("Toggle cycle",cycle+1)
    wait(lambda:text(4)=="Подключить" and u.IsWindowEnabled(control(4)))
    command(4)
    wait(lambda:text(4)=="Отключить" and u.IsWindowEnabled(control(4)))
    command(4)
    wait(lambda:text(4)=="Подключить" and u.IsWindowEnabled(control(4)))
print("Win32 one-button reconnect OK")

from test_service import hosted_windows, crash_test_service
if hosted_windows():
    def selected_id():
        return subprocess.check_output(['dist/VelaEngine.exe','list']).split(b'\t')[0]
    def running():
        return subprocess.run(['dist/VelaEngine.exe','status'],stdout=subprocess.DEVNULL,timeout=10).returncode==2
    saved_id=selected_id()
    command(4)
    wait(lambda:text(4)=="Отключить" and u.IsWindowEnabled(control(4)))
    u.FindWindowW.restype=w.HWND
    u.FindWindowW.argtypes=[w.LPCWSTR,w.LPCWSTR]
    command(21)
    wait(lambda:u.FindWindowW('VelaRouteSettings',None) and not u.IsWindowEnabled(h))
    prefs=u.FindWindowW('VelaRouteSettings',None)
    for attempt in (1,2):
        crash_test_service()
        wait(lambda:running() and text(4)=="Отключить" and u.IsWindowEnabled(control(4)))
        assert selected_id()==saved_id
        if attempt==1:
            assert u.FindWindowW('VelaRouteSettings',None)==prefs and not u.IsWindowEnabled(h)
            assert not u.IsWindowEnabled(u.GetDlgItem(prefs,50))
            print('Recovery with settings open OK')
            u.SendMessageW(prefs,16,0,0)
            wait(lambda:u.IsWindowEnabled(h))
        print('Win32 automatic recovery OK',attempt)
    crash_test_service()
    wait(lambda:text(4)=="Подключить" and u.IsWindowEnabled(control(4)))
    time.sleep(5)
    assert not running() and selected_id()==saved_id
    command(4)
    wait(lambda:text(4)=="Отключить" and u.IsWindowEnabled(control(4)))
    command(4)
    wait(lambda:text(4)=="Подключить" and u.IsWindowEnabled(control(4)))
    time.sleep(5)
    assert subprocess.run(['dist/VelaEngine.exe','status'],timeout=10).returncode==1
    print('Win32 recovery limit and manual disconnect OK')
def adapter_up(name):
    # Read IP_ADAPTER_ADDRESSES through OperStatus without a PowerShell/CIM query.
    class Adapter(c.Structure):
        pass
    ptr=c.POINTER(Adapter)
    Adapter._fields_=[
        ('alignment',c.c_uint64),('next',ptr),('adapter_name',c.c_void_p),
        ('addresses',c.c_void_p*4),('dns_suffix',c.c_void_p),('description',c.c_void_p),
        ('friendly_name',c.c_wchar_p),('physical_address',c.c_byte*8),
        ('physical_length',w.DWORD),('flags',w.DWORD),('mtu',w.DWORD),
        ('if_type',w.DWORD),('oper_status',w.DWORD)]
    query=c.WinDLL('iphlpapi').GetAdaptersAddresses
    query.argtypes=[w.DWORD,w.DWORD,c.c_void_p,ptr,c.POINTER(w.DWORD)]
    query.restype=w.DWORD
    size=w.DWORD(16384)
    for _ in range(3):
        buf=c.create_string_buffer(size.value)
        item=c.cast(buf,ptr)
        rc=query(0,0,None,item,c.byref(size))
        if rc==111: continue  # ERROR_BUFFER_OVERFLOW
        if rc: raise c.WinError(rc)
        while item:
            if item.contents.friendly_name==name:
                return item.contents.oper_status==1  # IfOperStatusUp
            item=item.contents.next
        return False
    raise RuntimeError('Adapter list kept changing')

def check_proxy_recovery(label, adapter):
    # Synthetic unreachable peers. A restored adapter must not imply a healthy tunnel.
    if not hosted_windows(): return
    before=selected_id()
    def state():
        return subprocess.run(['dist/VelaEngine.exe','status'],stdout=subprocess.DEVNULL,timeout=10).returncode
    def ready():
        code=state()
        assert code!=6, 'Unexpected positive health for '+label
        assert 'Подключено' not in text(11)
        return code in (5,7) and text(4)=='Отключить' and u.IsWindowEnabled(control(4))
    try:
        command(4)
        wait(ready)
        crash_test_service()
        wait(ready)
        assert selected_id()==before
        wait(lambda:adapter_up(adapter))
        wait(lambda:ready() and 'Нет подтверждения' in text(11))
        assert state()==7
        command(4)
        wait(lambda:text(4)=='Подключить' and u.IsWindowEnabled(control(4)))
        assert state()==1 and selected_id()==before
        print(label,'Win32 recovery, adapter, negative health and stop OK',flush=True)
    finally:
        subprocess.run(['dist/VelaEngine.exe','stop'],timeout=35,check=True)

command(7)
wait(lambda:u.IsWindowEnabled(control(7)) and text(7)=="Пинг всех")
def first():
    return subprocess.check_output(['dist/VelaEngine.exe','list']).decode().splitlines()[0].split('\t')[1]
assert first()=="Нидерланды"
u.SendMessageW(control(9),390,1,0)
u.SendMessageW(h,273,65536+9,control(9))
wait(lambda:"Отключено" in text(11) and u.SendMessageW(control(9),392,0,0)==0)
assert first()!="Нидерланды"
print('Profile UI and selection OK')
time.sleep(.4)
# Capture only the test window with synthetic profile names.
def capture(h,path):
    g=c.WinDLL('gdi32')
    rect=w.RECT()
    u.GetClientRect(h,c.byref(rect))
    width,height=rect.right,rect.bottom
    u.GetDC.restype=g.CreateCompatibleDC.restype=g.CreateCompatibleBitmap.restype=g.SelectObject.restype=c.c_void_p
    dc=c.c_void_p(u.GetDC(h))
    mem=c.c_void_p(g.CreateCompatibleDC(dc))
    bmp=c.c_void_p(g.CreateCompatibleBitmap(dc,width,height))
    old=c.c_void_p(g.SelectObject(mem,bmp))
    u.PrintWindow(h,mem,3)
    g.SelectObject(mem,old)
    header=struct.pack('<IiiHHIIiiII',40,width,-height,1,32,0,0,0,0,0,0)
    buf=c.create_string_buffer(width*height*4)
    assert g.GetDIBits(mem,bmp,0,height,buf,header,0)
    raw=buf.raw
    def chunk(tag,b):
        return struct.pack('>I',len(b))+tag+b+struct.pack('>I',zlib.crc32(tag+b))
    pixels=bytearray(width*height*3)
    for i in range(3):pixels[i::3]=raw[2-i::4]
    assert len(set(pixels)) > 10, 'Blank window capture: '+path
    scan=b''.join(b'\0'+pixels[y*width*3:(y+1)*width*3] for y in range(height))
    open(path,'wb').write(b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',width,height,8,2,0,0,0))+chunk(b'IDAT',zlib.compress(scan))+chunk(b'IEND',b''))
    
    
u.FindWindowW.restype=w.HWND
u.FindWindowW.argtypes=[w.LPCWSTR,w.LPCWSTR]
assert u.IsZoomed(h)
u.ShowWindow(h,9)
u.MoveWindow(h,0,0,808,640,1)
time.sleep(.4)
assert not u.IsZoomed(h) and u.IsWindowEnabled(control(2))
def width(n):
    r=w.RECT()
    u.GetWindowRect(control(n),c.byref(r))
    return r.right-r.left
small=width(9)
u.ShowWindow(h,3)
wait(lambda:u.IsZoomed(h))
time.sleep(.5)
assert width(9)>=small
paste('hysteria2://'+os.urandom(16).hex()+'@127.0.0.1:443?alpn=h3&security=tls&sni=example.org#Helsinki',True)
wait(lambda:count()==4 and u.IsWindowEnabled(control(4)))
assert first()=='Helsinki'
check_proxy_recovery('Hysteria 2','VelaRouteHY2')
time.sleep(.5)
import winreg
def check_theme(expected, name):
    assert text(19) == 'Тема: ' + name
    with winreg.OpenKey(winreg.HKEY_CURRENT_USER, r'Software\VelaRoute') as k:
        assert winreg.QueryValueEx(k,'Theme')[0] == expected
assert text(19)=='Тема: системная'
command(19)
check_theme(1,'тёмная')
u.SendMessageW(h,26,0,0)
check_theme(1,'тёмная')
time.sleep(.25)
capture(h,'dark.png')
def open_settings():
    command(21)
    wait(lambda:u.FindWindowW('VelaRouteSettings',None))
    return u.FindWindowW('VelaRouteSettings',None)
for mode in (2,1,3,0):
    prefs=open_settings()
    assert all(u.GetDlgItem(prefs,i) for i in range(50,58))
    assert u.IsWindowEnabled(u.GetDlgItem(prefs,64)), "DNS check unavailable"
    if mode==2:
        time.sleep(.25)
        capture(prefs,'settings.png')
    u.SendMessageW(prefs,273,50+mode,u.GetDlgItem(prefs,50+mode))
    wait(lambda:u.IsWindowEnabled(control(4)))
    saved=subprocess.check_output(['dist/VelaEngine.exe','settings']).decode().split()
    assert saved[:3]==[str(mode),'2.14.1','3.1.20261116'], saved
print('Settings DNS choices and bundled engine versions OK')
command(19)
check_theme(2,'светлая')
time.sleep(.25)
capture(h,'preview.png')
assert open('dark.png','rb').read()!=open('preview.png','rb').read()
command(19)
check_theme(0,'системная')
command(6)
wait(lambda:u.FindWindowW('VelaRouteDeleteProfile',None))
dlg=u.FindWindowW('VelaRouteDeleteProfile',None)
u.SendMessageW(dlg,273,41,u.GetDlgItem(dlg,41))
wait(lambda:count()==3 and u.IsWindowEnabled(control(4)))
print("Maximize, restore, HY2 UI import and deletion OK")
u.FindWindowW.restype=w.HWND
u.FindWindowW.argtypes=[w.LPCWSTR,w.LPCWSTR]
def dialog():return u.FindWindowW('VelaRouteDeleteProfile',None)
def show_dialog():
    command(6)
    wait(lambda:dialog() and not u.IsWindowEnabled(h))
    return dialog()
def unchanged():
    wait(lambda:not dialog() and u.IsWindowEnabled(h))
    assert count()==3 and first()==saved
saved=first()
d=show_dialog()
wait(lambda:u.IsWindowVisible(d))
u.UpdateWindow(d)
time.sleep(0.5)
capture(d,'delete.png')
u.SendMessageW(d,273,40,u.GetDlgItem(d,40))
unchanged()
d=show_dialog()
u.SendMessageW(d,16,0,0)
unchanged()
for key in [27,13]:
    d=show_dialog()
    u.PostMessageW(d,256,key,0)
    unchanged()
d=show_dialog()
u.SendMessageW(d,273,41,u.GetDlgItem(d,41))
wait(lambda:count()==2 and u.IsWindowEnabled(control(4)))
assert first()!=saved
export['userName']='Проверка'
wait(lambda:u.IsWindowEnabled(control(3)) and u.IsWindowEnabled(h))
paste("vpn://"+base64.urlsafe_b64encode(json.dumps(export).encode()).decode(),False)
command(3)
wait(lambda:count()==3 and u.IsWindowEnabled(control(4)))
print('Delete dialog cancel, close, Escape, Enter and confirmed deletion OK')

command(22)
wait(lambda:dialog() and u.IsWindowVisible(dialog()) and not u.IsWindowEnabled(h) and u.GetDlgItem(dialog(),42))
d=dialog()
edit=u.GetDlgItem(d,42)
title=c.create_unicode_buffer('Vela Test')
assert u.SendMessageW(edit,12,0,c.addressof(title))
buf=c.create_unicode_buffer(80)
u.SendMessageW(edit,13,80,c.addressof(buf))
assert buf.value==title.value
u.SendMessageW(d,273,41,u.GetDlgItem(d,41))
wait(lambda:count()==3 and first()=='Vela Test')
print('Rename without duplicating profiles OK')

# Use a synthetic profile. Exercise the real clipboard, encrypted store and list.
wait(lambda:u.IsWindowEnabled(control(4)))
paste('vless://12345678-1234-1234-1234-123456789abc@192.0.2.9:443?security=reality&type=tcp&sni=example.com&pbk=eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHg&sid=aabb&flow=xtls-rprx-vision#Reality%20Test',True)
wait(lambda:count()==4 and u.IsWindowEnabled(control(4)))
row=subprocess.check_output(['dist/VelaEngine.exe','list']).decode().splitlines()[0].split('\t')
assert row[1]=='Reality Test' and row[3:]==['xr','192.0.2.9']
time.sleep(.4)
capture(h,'reality.png')
check_proxy_recovery('VLESS REALITY','VelaRouteXR')
d=show_dialog()
u.SendMessageW(d,273,41,u.GetDlgItem(d,41))
wait(lambda:count()==3 and u.IsWindowEnabled(control(4)))
assert first()!='Reality Test'
print('VLESS REALITY import, list and removal OK')

paste('vless://12345678-1234-1234-1234-123456789abc@192.0.2.9:443?security=tls&type=xhttp&sni=example.com&path=%2Ftest&fp=firefox&alpn=h2&mode=auto#XHTTP%20Test', True)
wait(lambda:count()==4 and u.IsWindowEnabled(control(4)))
row=subprocess.check_output(['dist/VelaEngine.exe','list']).decode().splitlines()[0].split('\t')
assert row[1]=='XHTTP Test' and row[3:]==['xhttp','192.0.2.9']
check_proxy_recovery('VLESS XHTTP','VelaRouteXR')
d=show_dialog()
u.SendMessageW(d,273,41,u.GetDlgItem(d,41))
wait(lambda:count()==3 and u.IsWindowEnabled(control(4)))
print('Direct XHTTP clipboard import and removal OK')
