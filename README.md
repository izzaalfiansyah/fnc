# FNC - Point of Sales System

FNC is a modern, high-performance Point of Sales (POS) system designed for efficient store management. Built with a robust Go backend and a reactive Svelte 5 frontend, it provides a seamless experience for both developers and users.

## 🚀 Tech Stack

### Backend
- **Language:** Go
- **API Framework:** [Huma](https://huma.rocks/) with [Gin](https://gin-gonic.com/)
- **Database:** PostgreSQL with [GORM](https://gorm.io/)
- **Live Reload:** [Air](https://github.com/air-verse/air)

### Frontend
- **Framework:** [Svelte 5](https://svelte.dev/) & [SvelteKit](https://kit.svelte.dev/)
- **Styling:** [Tailwind CSS 4](https://tailwindcss.com/)
- **UI Components:** [shadcn-svelte](https://shadcn-svelte.com/)
- **Data Tables:** [TanStack Table](https://tanstack.com/table)
- **Package Manager:** [Bun](https://bun.sh/)

## 📂 Project Structure

```text
.
├── app/
│   ├── backend/      # Go API implementation
│   └── frontend/     # SvelteKit web application
└── README.md
```

## 🛠️ Getting Started

### Prerequisites
- Go 1.22+
- PostgreSQL
- Bun (or Node.js/npm)
- [Air](https://github.com/air-verse/air) (for backend development)

### Setup Backend

1. Navigate to the backend directory:
   ```bash
   cd app/backend
   ```
2. Create a `.env` file:
   ```bash
   cp .env.example .env
   ```
   *Modify `.env` with your database credentials and application settings.*
3. Run migrations and seeds:
   ```bash
   make db-migrate
   make db-seed
   ```
4. Start development server:
   ```bash
   make dev
   ```

### Setup Frontend

1. Navigate to the frontend directory:
   ```bash
   cd app/frontend
   ```
2. Install dependencies:
   ```bash
   bun install
   ```
3. Start development server:
   ```bash
   bun run dev
   ```

## ✨ Features
- **Modular Architecture:** Easy to extend with new features.
- **Modern UI/UX:** Fast and responsive interface using Svelte 5 runes.
- **Type Safety:** Strong typing from backend to frontend.
- **Automated Documentation:** API documentation generated via Huma.
