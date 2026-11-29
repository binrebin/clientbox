"""nlu pod."""

from common.server import run
from nlu.service import register

if __name__ == "__main__":
    run("nlu", register)
