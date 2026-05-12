import os

MONGO_URI = os.environ.get("MONGO_URI", "mongodb://localhost:27017/")
MONGO_DATABASE = os.environ.get("MONGO_DATABASE", "users")
KEY = os.environ.get("KEY")
TOKEN = os.environ.get("TOKEN", "token")
URL = os.environ.get("GRPC_ADDRESS", "amizone.fly.dev:443")
MONGO_COLLECTION = "profile"
DEV_MODE = os.environ.get("DEV_MODE", "False")
TEST_TOKEN = os.environ.get("TEST_TOKEN", "")
PORT = int(os.environ.get("PORT", "3333"))
WEBHOOK_URL = os.environ.get("WEBHOOK_URL", "")
WEBHOOK_PATH = os.environ.get("WEBHOOK_PATH", "telegram-webhook")
WEBHOOK_SECRET_TOKEN = os.environ.get("WEBHOOK_SECRET_TOKEN", "")
