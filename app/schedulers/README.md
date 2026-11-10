# `/app/schedulers`

The `/app/schedulers` directory contains scheduled tasks (cron jobs) responsible for executing background processes automatically at predefined intervals or specific times.

Keeping scheduled tasks separate from the application initialization logic helps maintain a clean, modular, and maintainable project structure. Each cron job should handle a specific task, such as synchronizing data, cleaning temporary records, or processing pending transactions.

All cron jobs are registered and started through the `/app/initializers/cron.go` file. This ensures that scheduled tasks are initialized centrally when the application starts, rather than being executed directly from the `main.go` file.

**Example structure:**

```text
/app
├── schedulers/
│   ├── sync.go
│   ├── expiration.go
│   └── cleanup.go
│
├── initializers/
│   └── cron.go
│
└── main.go
```

**Initialization workflow:**

1. Each scheduled task is defined independently inside the `/app/schedulers` directory.
2. The `/app/initializers/cron.go` file registers and configures all scheduled tasks.
3. The cron initializer is called from the application's startup process.
4. Once initialized, scheduled tasks run automatically according to their configured schedules.

This approach centralizes cron job management while keeping individual background tasks independent and reusable.