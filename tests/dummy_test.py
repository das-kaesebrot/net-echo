from http import HTTPStatus
from fastapi.testclient import TestClient

from app.main import app

client = TestClient(app)

def test_should_succeed():
    response = client.get("/")
    assert response.status_code == HTTPStatus.OK
    