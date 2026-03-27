from fastapi import FastAPI

app = FastAPI()

@app.on_event("shutdown")
def shutdown_event():
    print("Shutting down...")

@app.get("/ping")
def ping():
    return {"message": "pong"}