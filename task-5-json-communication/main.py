from fastapi import FastAPI
from client import get_user_from_go

app = FastAPI()

@app.get("/ping")
def ping():
    return {"message": "pong"}

@app.get("/user/{user_id}")
def get_user(user_id: str):
    return get_user_from_go(user_id)