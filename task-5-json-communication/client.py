import requests

GO_URL = "http://localhost:8080"

def get_user_from_go(user_id: str):
    response = requests.get(f"{GO_URL}/user/{user_id}")
    return response.json()