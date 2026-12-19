param(
    [ValidateSet("Arma", "Disarma", "RipristinaOra")]
    [string]$Azione = "Arma",
    [int]$SecondiAttesa = 60
)

$Sentinella = Join-Path $env:TEMP "unisci_ripristino_armato.flag"
$ChiaveReg = "HKCU:\Software\Microsoft\Windows\CurrentVersion\Internet Settings"

function Invoke-Ripristino {
    Remove-ItemProperty -Path $ChiaveReg -Name AutoConfigURL -ErrorAction SilentlyContinue
    Set-ItemProperty -Path $ChiaveReg -Name ProxyEnable -Value 0 -ErrorAction SilentlyContinue
    Get-Process -Name "unisci" -ErrorAction SilentlyContinue | Stop-Process -Force
    Remove-Item $Sentinella -Force -ErrorAction SilentlyContinue
    Write-Host "Ripristino eseguito: file PAC rimosso e navigazione diretta ripristinata."
}

switch ($Azione) {
    "RipristinaOra" { Invoke-Ripristino }
    "Disarma" {
        Remove-Item $Sentinella -Force -ErrorAction SilentlyContinue
        Write-Host "Ripristino automatico disarmato: connessione funzionante."
    }
    "Arma" {
        Set-Content -Path $Sentinella -Value (Get-Date).ToString("o")
        Write-Host "Ripristino automatico armato a $SecondiAttesa secondi."
        Start-Job -ScriptBlock {
            param($Sec, $Flag, $Key)
            Start-Sleep -Seconds $Sec
            if (Test-Path $Flag) {
                Remove-ItemProperty -Path $Key -Name AutoConfigURL -ErrorAction SilentlyContinue
                Set-ItemProperty -Path $Key -Name ProxyEnable -Value 0 -ErrorAction SilentlyContinue
                Get-Process -Name "unisci" -ErrorAction SilentlyContinue | Stop-Process -Force
                Remove-Item $Flag -Force -ErrorAction SilentlyContinue
            }
        } -ArgumentList $SecondiAttesa, $Sentinella, $ChiaveReg | Out-Null
    }
}
