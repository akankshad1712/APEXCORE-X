from fastapi import FastAPI
from pydantic import BaseModel, Field
from typing import List

app = FastAPI(title="APEXCORE-X Diagnostics", version="1.0.0")

class Signal(BaseModel):
    name: str = Field(min_length=1, max_length=64)
    value: float
    threshold: float

class CorrelationRequest(BaseModel):
    node_id: str = Field(min_length=1, max_length=128)
    signals: List[Signal] = Field(min_length=1, max_length=100)

@app.get("/healthz")
def health():
    return {"status": "UP"}

@app.post("/api/v1/diagnostics/correlate")
def correlate(request: CorrelationRequest):
    exceeded = [s for s in request.signals if s.value >= s.threshold]
    if len(exceeded) >= 2:
        severity = "CRITICAL"
    elif len(exceeded) == 1:
        severity = "WARNING"
    else:
        severity = "INFO"
    return {
        "node_id": request.node_id,
        "severity": severity,
        "correlated": len(exceeded) >= 2,
        "triggered_signals": [{"name": s.name, "value": s.value, "threshold": s.threshold} for s in exceeded],
        "recommendation": "Review node capacity and recent workload changes" if exceeded else "Continue monitoring",
        "automated_remediation": False
    }
