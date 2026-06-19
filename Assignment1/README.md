# BuildGram API

## Assignment 1 Overview


The assignment implements core social media functionality including:

* User creation
* User profile retrieval
* Post creation
* Viewing all posts
* Viewing a single post with its comments
* Liking posts
* Adding comments to posts

All data is stored in memory using Go slices. No database is used in this assignment.

The project also includes:

* Request validation using `ShouldBindJSON`
* Standardized JSON responses
* Route grouping using Gin Router Groups
* Custom request logger middleware

---

## How to Run

### Prerequisites

* Go 1.24+ (or any recent Go version)
* Git (optional)

### Install Dependencies

Clone the repository and move into the project directory:

```bash
git clone https://github.com/Kavyaa409/Assignment1_Buildgram.git
cd Assignment1_Buildgram
```

Install dependencies:

```bash
go mod tidy
```

### Run the Server

Start the server:

```bash
go run .
```

The API will start on:

```text
http://localhost:8080
```

---

## Project Structure

```text
Assignment1_Buildgram/
│
├── main.go
├── handlers.go
├── models.go
├── storage.go
├── middleware.go
├── responses.go
├── go.mod
├── go.sum
├── .gitignore
└── README.md
```

### File Descriptions

| File          | Purpose                                        |
| ------------- | ---------------------------------------------- |
| main.go       | Application entry point and route registration |
| handlers.go   | All API endpoint handlers                      |
| models.go     | User, Post and Comment data models             |
| storage.go    | In-memory storage and ID counters              |
| middleware.go | Custom request logger middleware               |
| responses.go  | Standardized success/error response helpers    |

---

## API Reference

### 1. Create User

**Method:** POST

**Route:**

```text
/api/v1/users
```

**Request Body:**

```json
{
  "username": "kavya",
  "email": "kavya@example.com",
  "bio": "Go developer"
}
```

**Description:**

Creates a new user.

---

### 2. Get User Profile

**Method:** GET

**Route:**

```text
/api/v1/users/:id
```

**Description:**

Returns a user by ID.

**Example:**

```text
GET /api/v1/users/1
```

---

### 3. Create Post

**Method:** POST

**Route:**

```text
/api/v1/posts
```

**Request Body:**

```json
{
  "userID": 1,
  "imageURL": "https://example.com/image.jpg",
  "caption": "My first post"
}
```

**Description:**

Creates a new post.

---

### 4. Get All Posts

**Method:** GET

**Route:**

```text
/api/v1/posts
```

**Description:**

Returns all posts in the system.

---

### 5. Get Single Post with Comments

**Method:** GET

**Route:**

```text
/api/v1/posts/:id
```

**Description:**

Returns a post and all comments associated with it.

**Example:**

```text
GET /api/v1/posts/1
```

---

### 6. Like a Post

**Method:** POST

**Route:**

```text
/api/v1/posts/:id/like
```

**Description:**

Increments the post's like count.

**Example:**

```text
POST /api/v1/posts/1/like
```

---

### 7. Add Comment

**Method:** POST

**Route:**

```text
/api/v1/posts/:id/comments
```

**Request Body:**

```json
{
  "userID": 1,
  "text": "Amazing photo!"
}
```

**Description:**

Adds a comment to a specific post.

---

## Standard Response Format

### Success Response

```json
{
  "status": "success",
  "data": {}
}
```

### Error Response

```json
{
  "status": "error",
  "message": "human readable error message"
}
```

---

## Middleware

The project includes a custom request logger middleware.

For every request it logs:

* HTTP Method
* Request Path
* Processing Time (Latency)

Example output:

```text
[BuildGram] POST /api/v1/users | 204.75µs
[BuildGram] GET /api/v1/posts | 87.10µs
```

---

## Notes

* Data is stored entirely in memory.
* All data will be lost when the server restarts.
* No database is used in this assignment.
* IDs are generated automatically using in-memory counters.

---
