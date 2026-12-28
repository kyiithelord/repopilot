from fastapi import FastAPI
import os

app = FastAPI()


class Greeter:
    def hello(self, name: str) -> str:
        return f"Hello, {name}"


def main() -> None:
    print(Greeter().hello("developer"))
