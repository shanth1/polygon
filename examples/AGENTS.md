# Examples (Container Workloads) — Agent Instructions

## Purpose
Minimal, standalone Linux container images and scripts demonstrating that unmodified programs run inside Polygon as if in a real Linux network environment.

## Rules
- Keep MVP examples domain-agnostic (no rocket or dog domain logic).
- Provide a tiny Alpine/BusyBox or minimal Go workload capable of ICMP `ping` and simple TCP/UDP communication using standard Linux interfaces (`eth0`) and injected `POLYGON_*` environment variables.
- Workloads must never depend on Polygon's Go core or HTTP API.
- Zero comments in Dockerfiles, shell scripts, or source files.
