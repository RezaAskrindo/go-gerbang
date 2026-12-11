
# go-gerbang

Go Gerbang adalah Api Gateway menggunakan bahasa Go

## Persyaratan

1. Menggunakan framework [Gofiber](https://gofiber.io)
2. Database menggunakan PostgreSQL dengan nama database apigateway

## Alamat Migrasi

```bash
{PATH}:{PORT}/migration
```

## Swagger

untuk mengupdate swagger gunakan syntax berikut:
```bash
swag init
```

## Untuk push tanpa mengganti Git setup
```bash
git push https://github.com/RezaAskrindo/go-gerbang.git main
```
dimana main adalah branch-name

## Setting Env
Untuk penggunaan ENV silahkan cek email atau WA

## Deploy For LINUX
env GOOS=linux GOARCH=amd64 go build -o apigateway-9000

OR

[WINDOWS] $env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"; go build -ldflags="-s -w" -o apigateway-9000

OR

[MACOS] CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o apigateway-9000

If env not work

## Running in background in LINUX
./golangapp/apigateway-9000 & disown

## For Alpine OS
[MACOS] CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o go-gerbang .

[WINDOWS] $env:CGO_ENABLED="0"; $env:GOOS="linux"; $env:GOARCH="amd64"; go build -ldflags="-s -w" -o go-gerbang .

## Send File with SCP
Build one file:
tar -czf deploy.tar.gz go-gerbang .env web/

Send file:
scp deploy.tar.gz root@202.155.94.33:/home/gerbang/

Extract file:
cd ../home/gerbang
tar -xzf deploy.tar.gz


## GIT HELPER

UNDO ALL COMMIT: git reset --soft HEAD~1
