# MapReduce (Go)

Butuh Go 1.27 di Linux, macOS, atau WSL.

## Build
```bash
make build plugins
```

## Jalankan
Terminal 1:
```bash
mkdir -p run && cd run
../bin/mr coordinator /tmp/mr-sock ../pre/pg-*.txt
```
Terminal 2 dan seterusnya:
```bash
cd run
../bin/mr worker ../internal/mrapps/wc.so /tmp/mr-sock
```
Hasil:
```bash
cat mr-out-* | sort | head
```

## Versi sequential (di folder run, menimpa mr-out-0)
```bash
../bin/mr sequential ../internal/mrapps/wc.so ../pre/pg-*.txt
```

## Tes dan bersih-bersih
```bash
make test
make clean
```

## Dashboard (Docker, PowerShell)
```powershell
docker run --rm -it --name mr -p 8080:8080 -v "${PWD}:/app" -w /app golang:1.27 bash
```
Di dalam container:
```bash
make build plugins && mkdir -p run && cd run
../bin/mr coordinator --ui :8080 /tmp/mr-sock ../pre/pg-*.txt
```
Buka http://localhost:8080, lalu jalankan worker di terminal lain. Tekan Ctrl+C untuk berhenti.
