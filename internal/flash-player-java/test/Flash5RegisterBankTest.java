import com.macromedia.flash.Flash5ActionStack;
import com.macromedia.flash.Flash5RegisterBank;

// Explicit behavioral fixture for the bounded extension, not a player oracle.
public final class Flash5RegisterBankTest {
    public static void main(String[] args) {
        Flash5RegisterBank bank = new Flash5RegisterBank();
        Flash5ActionStack a = new Flash5ActionStack(5, 10);
        Flash5ActionStack b = new Flash5ActionStack(5, 10);
        a.setRegisterBank(bank); b.setRegisterBank(bank);
        byte[] no = new byte[0];
        System.out.println(a.apply(0x87, new byte[]{0}, 0, 1)); // underflow
        System.out.println(a.apply(0x96, new byte[]{4,0}, 0, 2)); // unassigned
        byte[] str = {0,65,(byte)255,0};
        System.out.println(a.apply(0x96, str, 0, str.length));
        System.out.println(a.apply(0x87, new byte[]{0}, 0, 1));
        System.out.println(a.size()); // no pop
        str[1] = 90;
        System.out.println(a.apply(0x17, no, 0, 0));
        System.out.println(b.apply(0x96, new byte[]{4,0}, 0, 2));
        System.out.println(b.type(0));
        System.out.println(b.stringByte(0,0));
        System.out.println(b.stringByte(0,1));
        System.out.println(a.apply(0x96, new byte[]{7,42,0,0,0}, 0, 5));
        System.out.println(a.apply(0x87, new byte[]{3}, 0, 1));
        System.out.println(a.apply(0x87, new byte[]{4}, 0, 1));
        System.out.println(a.apply(0x87, new byte[]{3,0}, 0, 2));
        System.out.println(b.apply(0x96, new byte[]{4,3}, 0, 2));
        System.out.println(b.type(1));
        System.out.println(b.first(1));
        System.out.println(b.apply(0x96, new byte[]{7,1,0,0,0,4,4}, 0, 7));
        System.out.println(b.size()); // no partial push
        System.out.println(a.apply(0x87, new byte[]{0}, 0, 1)); // overwrite
        System.out.println(b.stringByte(0,0)); // prior stack value unchanged
        System.out.println(b.apply(0x96, new byte[]{4,0}, 0, 2));
        System.out.println(b.first(2));
        Flash5ActionStack old = new Flash5ActionStack(4, 2);
        old.setRegisterBank(bank);
        System.out.println(old.apply(0x96, new byte[]{0,65,0}, 0, 3));
        System.out.println(old.apply(0x87, new byte[]{0}, 0, 1));
        System.out.println(old.apply(0x96, new byte[]{4,0}, 0, 2));
        bank.clear();
        System.out.println(bank.isAssigned(0));
        System.out.println(b.apply(0x96, new byte[]{4,0}, 0, 2));
        System.out.println(b.first(2)); // clearing bank does not alter stack
    }
}
