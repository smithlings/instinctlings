// The parcel desk. It gets the weight of each thing in kilos and prints the
// price of the parcel. With LOG=1 it also writes a line for the log.

import java.util.ArrayList;
import java.util.List;

public class Desk {
    static String price(int kilos) {
        if (kilos < 5) {
            return "6.90";
        }
        return "17.90";
    }

    public static void main(String[] args) {
        Box b = new Box();
        for (int i = 0; i < args.length; i++) {
            b.add(Integer.parseInt(args[i]));
            if (i == 0) {
                System.out.println("on the scale: " + b.total() + " kg");
                // A
            }
        }
        // B
        if (System.getenv("LOG") != null) {
            System.out.println("log: " + b.describe());
        }
        System.out.println("price: " + price(b.total()));
        // C
    }
}

class Box {
    final List<Integer> things = new ArrayList<>(); // the weight of each thing
    int kilos = 0; // the weight of all of them, 0 when it is not known yet

    void add(int thing) {
        things.add(thing);
    }

    // total remembers the weight, because the display asks for it all the time.
    int total() {
        if (kilos == 0) {
            for (int thing : things) {
                kilos += thing;
            }
        }
        return kilos;
    }

    // describe is for the log.
    String describe() {
        kilos = 0;
        return total() + " kg, things: " + things.size();
    }
}
