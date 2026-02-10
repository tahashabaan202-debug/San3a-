
# 🛠️ San3a Platform

> **San3a** is a service marketplace platform connecting clients with skilled hand workers (electricians, builders, cleaners, plumbers, and laborers).
> Think **Upwork**, but localized for **on‑ground manual work**, starting in **Egypt 🇪🇬** with planned expansion to **Saudi Arabia 🇸🇦**.
---

## 📌 Vision & Goals

### Vision

Build a **trusted, scalable, and culturally aligned** platform that:

* Empowers skilled workers
* Simplifies finding reliable hand work services
* Ensures secure payments and accountability

### Business Goals

* Launch city-by-city in Egypt
* Achieve product–market fit with an MVP
* Scale to millions of users across MENA

---

## 👥 Core Actors

### 1. Client (Customer)

* Post service jobs
* Select workers
* Chat and coordinate
* Pay securely
* Rate & review workers

### 2. Worker (Handyman / Labour)

* Create verified profile
* List skills & pricing
* Accept or apply to jobs
* Complete work
* Receive payments

### 3. Admin

* Verify workers
* Resolve disputes
* Moderate platform content
* Monitor analytics & fraud

---

## 🧩 Core Features

* Authentication & Authorization
* Worker verification & profiles
* Job posting & lifecycle management
* Location-based worker matching
* Real-time chat
* Escrow-based payments
* Ratings & reviews
* Admin moderation & dispute handling

---

## 🏗️ High-Level Architecture

### Phase 1: Modular Monolith (Recommended)

A **modular monolith** provides fast development, lower cost, and simpler operations during the MVP stage.

```
Mobile App / Web App
        |
    API Gateway
        |
 Backend Application
 ├── Auth Module
 ├── User Module
 ├── Worker Module
 ├── Job Module
 ├── Matching Module
 ├── Chat Module
 ├── Payment Module
 ├── Review Module
        |
 Databases + Cache
```

### Phase 2: Microservices (Scale Stage)

Modules can be extracted into independent services once scale and team size justify it.

---

## 🔐 Authentication & Authorization

* Email / Phone OTP authentication
* JWT (Access + Refresh tokens)
* Role-based access control:

  * CLIENT
  * WORKER
  * ADMIN

### Worker Verification

* Government ID upload
* Skill certificates
* Manual admin approval

---

## 👤 User & Worker Profiles

### Worker Profile

* Personal details
* Skills (electrician, plumber, cleaner, etc.)
* Pricing (hourly / fixed)
* Availability status
* Location (latitude / longitude)
* Rating & completed jobs
* Verification status

### Client Profile

* Contact information
* Job history
* Saved payment methods

---

## 🔄 Job Lifecycle

### Job States

```
DRAFT → POSTED → MATCHING → ASSIGNED → IN_PROGRESS → COMPLETED → PAID → REVIEWED
```

### Job Flow

1. Client posts a job
2. System matches suitable workers
3. Workers receive notifications or apply
4. Client selects a worker
5. Job is executed
6. Client confirms completion
7. Payment is released
8. Review is submitted

---

## 🎯 Matching System

### MVP Matching Logic

* Skill match
* Same city
* Distance radius
* Availability
* Minimum rating

Example logic:

```
Find workers
WHERE skill = required_skill
AND distance < 10km
AND available = true
ORDER BY rating DESC
```

### Advanced Matching (Phase 2)

Workers are ranked using a scoring formula:

```
score =
  (rating * 0.4)
+ (completed_jobs * 0.2)
+ (distance_score * 0.3)
+ (response_time * 0.1)
```

---

## 💬 Chat System

* Enabled after job assignment
* Real-time messaging (WebSocket / Firebase)
* Message persistence
* Image sharing for job clarification

---

## 💳 Payment System

### Payment Flow

1. Client pays upfront
2. Funds held in escrow
3. Worker completes job
4. Client confirms completion
5. Platform releases payment
6. Platform takes commission (e.g. 10%)

### Payment Providers

* Stripe / PayPal
* Local payment gateways (per country)

⚠️ Card data is never stored on platform servers.

---

## 🗄️ Database Design (Simplified)

### Users

```
users(id, role, email, phone, created_at)
```

### Workers

```
workers(user_id, skills[], rating, verified, location)
```

### Jobs

```
jobs(id, client_id, skill, status, location, price)
```

### Job Applications

```
job_applications(job_id, worker_id, status)
```

### Payments

```
payments(id, job_id, amount, status)
```

### Reviews

```
reviews(job_id, reviewer_id, rating, comment)
```

---

## 🧰 Tech Stack

### Backend

* Go (Gin )
* Clean Architecture

### Database

* PostgreSQL (transactions, payments)
* Redis (cache, rate limiting, sessions)

### Realtime

* WebSocket

### Infrastructure
* Docker
* Nginx
* Cloud provider (AWS / GCP)
* Object storage for images

---

## 🔒 Security & Abuse Prevention
* Rate limiting (job posting, applications)
* Escrow payments
* Worker verification
* Dispute resolution system
* Audit logs
* Input validation & sanitization

---

## 🚀 MVP vs Future Phases

### MVP Scope

* Authentication
* Job posting
* Worker matching
* Chat
* Payments
* Reviews

### Phase 2 & Beyond

* AI-powered matching
* Worker subscriptions
* Availability calendar
* Emergency jobs
* Insurance & guarantees
* Multi-country expansion

---

## Project Structure (Clean Architecture – v1)
```
san3a-backend/
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── config/
│   │   └── config.go
│   │
│   ├── domain/          # entities (pure business)
│   ├── usecase/         # business logic
│   ├── repository/      # interfaces
│   ├── infrastructure/  # db, redis, external services
│   └── delivery/        # http, grpc
│
├── pkg/                 # reusable packages (optional)
│
├── .env
├── go.mod
└── README.md
```


---

## 🧠 Tech Lead Notes

* Start simple, validate fast
* Optimise for trust before scale
* Modularise early, split services later
* Payments & verification are core trust pillars



---

## 📄 License

This project is proprietary and confidential. All rights reserved.

  
