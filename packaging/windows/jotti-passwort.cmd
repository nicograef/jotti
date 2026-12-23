@echo off
REM jotti-Passwort zuruecksetzen - neues Einmalpasswort fuer einen ausgesperrten Admin.
REM
REM Fuer den Fall "der letzte Admin hat sein Passwort vergessen". Das alte Passwort gilt
REM danach nicht mehr, laufende Anmeldungen dieses Admins enden. Andere Daten bleiben
REM unveraendert. jotti muss laufen.
setlocal

echo Dieses Skript gibt einem Admin ein neues Einmalpasswort.
echo Sein altes Passwort gilt danach nicht mehr.
echo.
set NAME=
set /p NAME=Benutzername (leer lassen, wenn es nur einen Admin gibt):

echo.
docker exec jotti-backend-local jotti admin-zuruecksetzen "%NAME%"
if errorlevel 1 goto :error

echo.
echo Auf der Anmeldeseite "Neues Passwort festlegen" anklicken und beides eingeben.
pause
exit /b 0

:error
echo.
echo Es wurde kein Passwort geaendert.
echo Nennt die Meldung mehrere Admins, dieses Skript erneut starten und einen Namen eingeben.
echo Laeuft jotti nicht, zuerst jotti-start.exe doppelklicken.
pause
exit /b 1
