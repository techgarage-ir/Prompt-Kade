![Prompt Kade](https://raw.githubusercontent.com/techgarage-ir/Prompt-Kade/master/.github/logo.png)

<div style="text-align: center;">

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-000000?style=for-the-badge&logo=data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjI0IDExNSAxOTAgODAiPjxwYXRoIGQ9Im0yMTMuNzcgMTE1LjQxaC0xMzQuNTFsLTEwLjc2IDE1LjI3IDE0Mi43OC0uMDh6IiBmaWxsPSIjMDBhY2Q3Ii8+PHBhdGggZD0ibTIwOS4wMiAxNDcuMDZoLTE3NC4wN2wtMTEuMDcgMTUuMjEgMTgyLjY1LS4xM3oiIGZpbGw9IiMwMGFjZDciLz48cGF0aCBkPSJtMjA0LjI3IDE3OC43aC03NC4zN2wtMTAgMTUuMjcgODEuODgtLjA2eiIgZmlsbD0iIzAwYWNkNyIvPjwvc3ZnPg==&logoColor=white)
![Cloudflare D1](https://img.shields.io/badge/Cloudflare_D1-F38020?style=for-the-badge&logo=cloudflare&logoColor=white)
![Cloudflare R2](https://img.shields.io/badge/Cloudflare_R2-F38020?style=for-the-badge&logo=cloudflare&logoColor=white)
![CSS3](https://img.shields.io/badge/CSS3-1572B6?style=for-the-badge&logo=css3&logoColor=white)
![Bootstrap](https://img.shields.io/badge/Bootstrap-7952B3?style=for-the-badge&logo=bootstrap&logoColor=white)
![jQuery](https://img.shields.io/badge/jQuery-0769AD?style=for-the-badge&logo=jquery&logoColor=white)

</div>

# Prompt Kade

Prompt Kade is a web application for managing and organizing your own personal library of AI prompts. It provides a simple interface to store, categorize and quickly find the prompts you need.

## Demo

![Screen Shot](https://raw.githubusercontent.com/techgarage-ir/Prompt-Kade/master/.github/screenshot.png)


## Features

* [X]  Tagging
* [X]  Responsive
* [X]  Dynamic filtering
* [X]  Light/dark mode toggle
* [ ]  Dashboard
* [ ]  Tags/Models management

## Installation

Clone the project

```bash
  git clone https://github.com/techgarage-ir/Prompt-Kade
```

Go to the project directory

```bash
  cd Prompt-Kade
```
### Environment Variables

To run this project, you will need to add the following environment variables to your .env file

```bash
nano .env
```

```
CLOUDFLARE_API_TOKEN=<Cloudflare API Token>
CLOUDFLARE_ACCOUNT_ID=<Cloudflare Account ID>
CLOUDFLARE_DATABASE_ID=<Cloudflare D1 Database ID>
CLOUDFLARE_BUCKET_NAME=<R2 Bucket Name>
CLOUDFLARE_R2_ACCESS_KEY_ID=<R2 Access Key ID>
CLOUDFLARE_R2_SECRET_ACCESS_KEY=<R2 Secret Access Key>
CLOUDFLARE_R2_PUBLIC_DOMAIN=<R2 Public Domain>
```
## Run

Install dependencies

```bash
  go mod tidy
```

Start the server

```bash
  go run .
```


## Authors

- [@techgarage-ir](https://github.com/techgarage-ir)

