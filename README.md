# ASCII Art Web

## Description
A Go web server that turns text into ASCII art using the standard, shadow and thinkertoy banners.

## Authors
Nada

## Usage
Without Docker: `go run .` then open http://localhost:8080

With Docker:

    docker build -t ascii-art-web:1.0 .
    docker run -d -p 8080:8080 --name ascii-web --label project=ascii-art-web ascii-art-web:1.0
    docker ps
    docker logs ascii-web

Inspect metadata:

    docker image inspect ascii-art-web:1.0 --format '{{json .Config.Labels}}'

Clean up unused objects:

    docker stop ascii-web
    docker rm ascii-web
    docker image prune -f
    docker builder prune -f

## Implementation details
For each input line, the server writes 8 rows. Each printable character (ASCII 32-126) takes 9 lines in the banner file, so its block starts at (code - 32) * 9, after one empty line.
