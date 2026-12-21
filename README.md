# Shorturl

Front end just vibe out, backend using golang mux+gorm 

## Build guide

1. Using Docker compose
    ```bash
    git clone https://github.com/IanChenTTT/shortUrl.git
    cp ./backend/.test_env ./backend/.env # change your env
    docker compose up -d # detach mode 
    docker compose down #
    ```
    - TODO right now volume is not bind mount to host machine

2. Just build(you need http file server or uncomment api.go file server and change serve directory)
    ```bash
    git clone https://github.com/IanChenTTT/shortUrl.git
    cd backend
    cp ./.test_env ./.env
    go build -o build .
    cd ..
    ./build
    cliHttpServer serve ./frontend
    ```
3. setting up caddy service in host and use conf

## Demo
https://github.com/user-attachments/assets/5e80ec0f-3bd4-4c41-9308-dab30399ae0b


## ER

![image](./shortER.svg)

## TODO

Low(L) High(H) Mid(M)
- Service diagram (M)
- Refactor code? (L)
- mount db outside of container, maybe migrate on host?

