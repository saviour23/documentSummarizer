from fastapi import APIRouter

from app.api.routes import ask, health, summarize

router = APIRouter()
router.include_router(health.router)
router.include_router(summarize.router)
router.include_router(ask.router)
