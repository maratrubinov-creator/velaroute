import os, subprocess

def hosted_windows():
    return (os.environ.get('GITHUB_ACTIONS')=='true' and os.environ.get('RUNNER_OS')=='Windows'
            and os.environ.get('GITHUB_REPOSITORY')=='maratrubinov-creator/velaroute')

def crash_test_service():
    if not hosted_windows(): raise RuntimeError('CI only')
    # Only the synthetic tunnel created on this workflow's Windows runner.
    script = r"""
    $ErrorActionPreference = 'Stop'
    $name = 'AmneziaWGTunnel$VelaRouteAWG'
    $svc = @(Get-CimInstance Win32_Service | Where-Object Name -eq $name)
    if ($svc.Count -ne 1 -or $svc[0].State -ne 'Running') { throw 'Expected running test service' }
    $p = Get-Process -Id $svc[0].ProcessId
    $null = $p.Handle
    if ($p.Path -ne (Join-Path $env:ProgramFiles 'VelaRouteAWG\VelaService.exe')) { throw 'Unexpected service image' }
    $p.Kill()
    if (!$p.WaitForExit(10000)) { throw 'Service process did not exit' }
    (Get-Service -Name $name).WaitForStatus('Stopped', [TimeSpan]::FromSeconds(10))
    """
    subprocess.run(['pwsh','-NoProfile','-Command',script],check=True,timeout=30)
