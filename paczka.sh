#!/bin/bash
# Składa pobierz/: ZIP do użycia bez internetu i sumy. Najpierw ./buduj.sh i narzedzia/paczka.py.
set -e
cd "$(dirname "$0")"
N=Spolszczenie-The-Drifter
[ -f wydanie/$N.exe ] && cp wydanie/$N.exe pobierz/
T=$(mktemp -d); mkdir $T/pobierz
cp pobierz/$N.exe CZYTAJ.txt $T/; cp pobierz/wersja.json pobierz/spolszczenie.zip $T/pobierz/
rm -f pobierz/$N.zip; (cd $T; zip -qrX - .) > pobierz/$N.zip; rm -rf $T
(cd pobierz; sha256sum *.exe *.zip > SHA256.txt; cat SHA256.txt)
