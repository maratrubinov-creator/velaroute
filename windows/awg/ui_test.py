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
assert u.SetWindowTextW(control(2),"vpn://invalid")
assert u.SendMessageW(control(2),14,0,0)==13
u.SendMessageW(int(sys.argv[1]),273,3,control(3))
for _ in range(60):
    if "(20)" in text(12): break
    time.sleep(.1)
print('UI result',ascii(text(11)),ascii(text(12)),u.SendMessageW(control(2),14,0,0))
assert "(20)" in text(12) and not u.SendMessageW(control(2),14,0,0)
print("Win32 import error and field clearing OK")
