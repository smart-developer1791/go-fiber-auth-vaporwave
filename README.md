# 🌴 Vaporwave Dimension Auth

![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Fiber](https://img.shields.io/badge/Fiber-v2-00ACD7?style=for-the-badge&logo=go&logoColor=white)
![SQLite](https://img.shields.io/badge/SQLite-3-003B57?style=for-the-badge&logo=sqlite&logoColor=white)
![Tailwind](https://img.shields.io/badge/Tailwind-3.0-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)
![Alpine.js](https://img.shields.io/badge/Alpine.js-3.x-8BC0D0?style=for-the-badge&logo=alpine.js&logoColor=white)
![Render](https://img.shields.io/badge/Deploy%20on-Render-46E3B7?style=for-the-badge&logo=render)

> 🎮 **A E S T H E T I C** 80s retrowave authentication system with immersive vaporwave visuals. Perspective grids, neon sunsets, floating statues, palm trees, and synthwave vibes!

## ✨ Features

- 🌅 **Retro Neon Sunset** — Animated gradient sun with horizontal scan lines
- 📐 **Perspective Grid Floor** — Infinite scrolling 80s-style grid
- 🌴 **Palm Tree Silhouettes** — Swaying tropical palms
- 🗿 **Floating Statues** — Classic vaporwave Greek aesthetics
- 📺 **VHS Scanlines** — Authentic retro CRT effect
- 💜 **Neon Color Palette** — Pink, cyan, purple gradient scheme
- ⚡ **Real-time Validation** — Async email availability & password strength
- 🔒 **Secure Auth** — bcrypt hashing, session management
- 📱 **Fully Responsive** — Works on all devices
- 🚫 **No CGO Required** — Pure Go SQLite driver

## 🎨 Visual Effects

| Effect | Description |
|--------|-------------|
| Grid Scroll | Infinite perspective grid animation |
| Sun Pulse | Glowing neon sunset with scan lines |
| Palm Sway | Gentle tropical breeze animation |
| Statue Float | Levitating Greek head sculptures |
| Neon Flicker | Authentic neon sign effect |
| Scanlines | VHS/CRT monitor overlay |

## 🛠️ Tech Stack

- **Backend:** Go 1.21+ with Fiber v2
- **Database:** SQLite (CGO-free via glebarez/sqlite)
- **ORM:** GORM
- **Frontend:** Alpine.js + Tailwind CSS
- **Fonts:** Press Start 2P, Orbitron
- **Auth:** bcrypt + secure sessions

## 🚀 Quick Start

Clone the repository:

```bash
git clone https://github.com/smart-developer1791/go-fiber-auth-vaporwave
cd go-fiber-auth-vaporwave
```

Install dependencies and run:

```bash
go mod tidy
go run .
```

Open [http://localhost:3000](http://localhost:3000)

## 🔐 Demo Account

```text
Email: demo@vaporwave.io
Password: demo1234
Phone: +1 (555) 867-5309
```

## 📁 Project Structure

```text
go-fiber-auth-vaporwave/
├── main.go              # Fiber server, GORM models, handlers
├── templates/
│   ├── login.html       # Vaporwave login page
│   ├── register.html    # Registration with password meter
│   └── dashboard.html   # Welcome dashboard
├── render.yaml          # Render deployment config
├── .gitignore
└── README.md
```

## ⚡ API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/login` | Login page |
| GET | `/register` | Registration page |
| GET | `/dashboard` | Protected dashboard |
| POST | `/api/login` | Authenticate user |
| POST | `/api/register` | Create new account |
| POST | `/api/validate` | Real-time field validation |
| POST | `/api/logout` | End session |

## 🔒 Security Features

- ✅ bcrypt password hashing (cost 10)
- ✅ HTTP-only session cookies
- ✅ Server-side validation
- ✅ SQL injection protection (GORM)
- ✅ XSS protection
- ✅ CSRF-safe API design

## 🎵 Vaporwave Aesthetic

```text
░█░█░█▀█░█▀█░█▀█░█▀▄░█░█░█▀█░█░█░█▀▀
░▀▄▀░█▀█░█▀▀░█░█░█▀▄░█▄█░█▀█░▀▄▀░█▀▀
░░▀░░▀░▀░▀░░░▀▀▀░▀░▀░▀░▀░▀░▀░░▀░░▀▀▀
```

---

## Deploy in 10 seconds

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy)
