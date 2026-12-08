# AGENTS.md — Backend

## What it is

The Laravel Go application that replaces the Go API and the Next.js admin panel
on the `experiment/laravel-go-backend-migration` branch. One image serves the
REST API, the Inertia admin panel, the public renderer and the queue worker.

## Status

Scaffold not written yet. Until it lands this directory holds only `theme/`
(the `templ` component library, unchanged) and `db/migrations/` (the schema to
port, including the RLS policies). The previous implementation is on `main` and
in this branch's history.

## Rules

The rules below `main` still apply until this file replaces them, in particular
the root invariants: tenant isolation with fail-closed RLS, content is data and
never code, explicit publishing, attribution of every mutation, sanitized HTML,
forward-only migrations, secrets only from env.

To be written with the scaffold: commands, layout, testing and the Inertia
boundary between the admin panel and the agent API.
