# Finanças Domésticas — AI-First

Sistema financeiro doméstico mobile-first (PWA) com agente especialista.

- Frontend: `apps/web` (Next.js + assistant-ui + AI SDK + shadcn/ui)
- Backend: `apps/api` (Go + Postgres)
- Infra: Fly.io (`gru`), dois apps: `financas-web` (público) e `financas-api` (rede privada)

## Documentos

- Design: `docs/superpowers/specs/2026-12-18-financas-domesticas-design.md`
- Plano Fase 1: `docs/superpowers/plans/2026-12-18-fase-1-fundacao-deploy.md`
- Deploy: `docs/deploy.md`

## Comandos

- `make run-api` — sobe a API Go local (`DATABASE_URL` default local)
- `make test-api` — roda os testes Go
