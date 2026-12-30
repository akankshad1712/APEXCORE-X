from fastapi.testclient import TestClient
from app.main import app
client = TestClient(app)

def test_health():
    assert client.get("/healthz").json()["status"] == "UP"

def test_two_thresholds_are_critical():
    response = client.post("/api/v1/diagnostics/correlate", json={
        "node_id":"edge-1",
        "signals":[{"name":"cpu","value":95,"threshold":80},{"name":"memory","value":90,"threshold":85}]
    })
    assert response.status_code == 200
    assert response.json()["severity"] == "CRITICAL"
    assert response.json()["automated_remediation"] is False

def test_no_threshold_is_info():
    response = client.post("/api/v1/diagnostics/correlate", json={
        "node_id":"edge-1","signals":[{"name":"cpu","value":10,"threshold":80}]
    })
    assert response.json()["severity"] == "INFO"

def test_one_threshold_is_warning():
    response = client.post("/api/v1/diagnostics/correlate", json={
        "node_id": "edge-1",
        "signals": [
            {"name": "cpu", "value": 95, "threshold": 80},
            {"name": "memory", "value": 60, "threshold": 85}
        ]
    })

    assert response.status_code == 200
    result = response.json()

    assert result["severity"] == "WARNING"
    assert result["correlated"] is False
    assert len(result["triggered_signals"]) == 1
    assert result["triggered_signals"][0]["name"] == "cpu"
    assert result["recommendation"] == "Review node capacity and recent workload changes"
    assert result["automated_remediation"] is False
