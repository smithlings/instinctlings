// The parcel desk. It gets the weight of each thing in kilos and prints the
// price of the parcel. With LOG=1 it also writes a line for the log.

class Box {
	things: number[] = []; // the weight of each thing
	kilos = 0; // the weight of all of them, 0 when it is not known yet

	add(thing: number): void {
		this.things.push(thing);
	}

	// total remembers the weight, because the display asks for it all the time.
	total(): number {
		if (this.kilos === 0) {
			for (const thing of this.things) {
				this.kilos += thing;
			}
		}
		return this.kilos;
	}

	// describe is for the log.
	describe(): string {
		this.kilos = 0;
		return `${this.total()} kg, things: ${this.things.length}`;
	}
}

function price(kilos: number): string {
	if (kilos < 5) {
		return "6.90";
	}
	return "17.90";
}

const b = new Box();
for (const [i, arg] of process.argv.slice(2).entries()) {
	b.add(Number(arg));
	if (i === 0) {
		console.log(`on the scale: ${b.total()} kg`);
		// A
	}
}
// B
if (process.env.LOG) {
	console.log(`log: ${b.describe()}`);
}
console.log(`price: ${price(b.total())}`);
// C
