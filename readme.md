# 🎵 Groupie Tracker

A dynamic web application that displays and manages music artist data, including their concert locations, dates, and relationships between performances and venues.

## 📋 Table of Contents

- [Overview](#overview)
- [Deployed website](#deployed-website)
- [Technologies Used](#technologies-used)
- [Getting Started](#getting-started)
- [API Documentation](#api-documentation)
- [Testing](#testing)
- [Authors](#authors)

## 🎯 Overview

Groupie Tracker is a web service that aggregates and displays information about music artists, their concert dates, locations, and relationships between different data points. It uses concurrent processing to efficiently fetch and manage data from multiple endpoints.

## 🌐 Deployed Website

The application is deployed and running live on Render.com. You can access it at:

https://groupie-tracker-1-1.onrender.com

The website is automatically updated whenever changes are pushed to the main branch.

## 🛠 Technologies Used

- **Backend**
  - Go (Golang)
  - Standard library packages:
    - `net/http` for HTTP server and client
    - `encoding/json` for JSON processing
    - `sync` for concurrency management
  - The application implements robust error handling:
    - Network request failures
    - Invalid JSON responses
    - Concurrent operation errors

- **Data Management**
  - JSON data format
  - RESTful API architecture
  - Concurrent data fetching

- **Frontend**
  - CSS

- **Docker**
  - Dockerfile (for manual image building)
  - build.sh (script to automatically build the image)

## 🚀 Getting Started

### Prerequisites

- Go 1.20 or higher

### Installation

1. Clone the repository:
```bash
git clone https://platform.zone01.gr/git/mkouvara/groupie-tracker.git
cd website
```

2. Run the application:
```bash
go run .
```

The application will be available at `http://localhost:8080`

## 📚 API Documentation

### Main Endpoints

1. **Artists API**
   - Endpoint: `https://groupietrackers.herokuapp.com/api/artists`
   - Returns: List of all artists with basic information

2. **Locations API**
   - Endpoint: `https://groupietrackers.herokuapp.com/api/locations`
   - Returns: Concert venue locations

3. **Dates API**
   - Endpoint: `https://groupietrackers.herokuapp.com/api/dates`
   - Returns: Concert dates for each artist

4. **Relations API**
   - Endpoint: `https://groupietrackers.herokuapp.com/api/relation`
   - Returns: Relationships between concerts, dates, and locations


## 🧪 Testing

The project includes comprehensive unit tests for data fetching and processing. Run the tests using:

```bash
go test ./... -v
```

Key test areas include:
- Artist data fetching
- Concurrent processing
- Error handling
- API response parsing

## 🤝 Authors

1. Marinos Kouvaras (mkouvara)
2. Ypatios Chaniotakos (ychaniot)


