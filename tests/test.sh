#!/bin/bash
set -euo pipefail

mkdir -p /logs/verifier
cd /tests
go run grade.go
