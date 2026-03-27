from fastapi import FastAPI
from pydantic import BaseModel

app = FastAPI(title="Python Service", version="1.0")


class StatusResponse(BaseModel):
    status: str

@app.get("/status", response_model=StatusResponse)
async def get_status():

    return StatusResponse(status="ok")