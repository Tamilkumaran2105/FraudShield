from fastapi import FastAPI

app = FastAPI(title="FraudShield ML Service", version="0.1.0")


@app.get("/healthz")
def liveness() -> dict[str, str]:
    return {"status": "ok"}


@app.get("/readyz")
def readiness() -> dict[str, str]:
    return {"status": "ready"}
