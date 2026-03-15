# Load Testing Results UNFINISHED

## Environment

- Date:
- Machine/CPU/RAM:
- Go version:
- DB version:
- Service commit:
- k6 version:

## Scenario

- Command:
  - `BASE_URL=http://localhost:8080 RATE=1000 DURATION=30s k6 run test/load/k6.js`
- Endpoints hit:
  - POST /api/auth
  - POST /api/sendCoin
  - GET /api/info
- Purpose:
  - Validate response-time and error-rate SLI under target load.

## Target SLIs

- p95 response time < 50 ms
- failed request rate < 0.01% (99.99% success)

## Summary

- Total requests:
- Request rate:
- p95 latency:
- Error rate:
- Thresholds passed:

## k6 Output

```text
Paste concise k6 summary output here.
```

## Notes

- Example tuning knobs:
  - RATE
  - DURATION
  - PRE_ALLOCATED_VUS
  - MAX_VUS
  - TRANSFER_AMOUNT
