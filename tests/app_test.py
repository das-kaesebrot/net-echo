import pytest
from http import HTTPStatus
from fastapi.testclient import TestClient

from app.main import app

@pytest.fixture
def client_host():
    return "127.0.0.1"

@pytest.fixture
def client(client_host):
    return TestClient(app, client=(client_host, 50000))

def test_get_plain_should_return_host(client_host, client):
    response = client.get("/plain")
    assert response.status_code == HTTPStatus.OK
    assert response.text == client_host