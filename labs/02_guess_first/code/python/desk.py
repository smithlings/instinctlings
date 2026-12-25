"""The parcel desk. It gets the weight of each thing in kilos and prints the
price of the parcel. With LOG=1 it also writes a line for the log."""

import os
import sys


class Box:
    def __init__(self) -> None:
        self.things: list[int] = []  # the weight of each thing
        self.kilos = 0  # the weight of all of them, 0 when it is not known yet

    def add(self, thing: int) -> None:
        self.things.append(thing)

    def total(self) -> int:
        """Remembers the weight, because the display asks for it all the time."""
        if self.kilos == 0:
            self.kilos = sum(self.things)
        return self.kilos

    def describe(self) -> str:
        """Is for the log."""
        self.kilos = 0
        return f"{self.total()} kg, things: {len(self.things)}"


def price(kilos: int) -> str:
    if kilos < 5:
        return "6.90"
    return "17.90"


b = Box()
for i, arg in enumerate(sys.argv[1:]):
    b.add(int(arg))
    if i == 0:
        print(f"on the scale: {b.total()} kg")
        # A
# B
if os.environ.get("LOG"):
    print("log: " + b.describe())
print("price: " + price(b.total()))
# C
