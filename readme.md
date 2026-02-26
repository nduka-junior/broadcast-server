# WebSocket Broadcast Server

A simple, real-time **broadcast WebSocket server** built in Go using **gorilla/websocket** and **gorilla/mux** (optional).  
Every message sent by any connected client is immediately broadcast to **all other connected clients** — like a basic chat room.

This project was created as a learning exercise based on the **roadmap.sh** Backend Developer path — specifically the WebSocket / real-time communication challenge where you build a broadcast-style server.

## Features

- Multiple clients can connect simultaneously via WebSocket (`/ws` endpoint)
- Any message sent by one client is instantly broadcast to **everyone** (including the sender)
- Thread-safe client management using `sync.Mutex`
- Graceful disconnection handling
- Simple terminal-based client included for easy testing
- No external database — pure in-memory broadcast

## Tech Stack

- Go (1.21+)
- gorilla/websocket — WebSocket protocol handling
- Cobra (optional) — if you want to make it a CLI tool later
- Standard library (`net/http`, `sync`, `bufio`, etc.)

## Installation & Usage

### 1. Clone the repo

```bash
git clone https://github.com/nduka-junior/websocket-broadcast.git
cd websocket-broadcast