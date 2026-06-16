# 🚗 Cars Viewer

## Overview
Cars Viewer is a web application built with Go that consumes the provided Cars API and displays information about car models, manufacturers, categories, and specifications.

## Project Structure

```text
├── cmd
│   └── main.go
├── internal
│   ├── api
│   │   └── client.go
│   ├── handlers
│   │   ├── car.go
│   │   ├── compare.go
│   │   ├── errors.go
│   │   ├── home.go
│   │   └── recommendations.go
│   ├── models
│   │   └── structs.go
│   └── service
│       └── cars_service.go
├── static
│   ├── css
│   │   └── style.css
│   └── images
│       └── car.png
├── templates
│   ├── 404.html
│   ├── 500.html
│   ├── car.html
│   ├── compare.html
│   ├── index.html
│   ├── recommendations.html
│   └── partials
│       ├── car-card.html
│       ├── footer.html
│       └── navbar.html
├── .gitignore
├── go.mod
└── README.md

```