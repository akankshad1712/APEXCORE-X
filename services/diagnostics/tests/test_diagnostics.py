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
