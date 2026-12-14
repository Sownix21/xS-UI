package org.xsui.relay;
public class DepositTest {
    public static void main(String[] args) {
        assert Deposit.amount("واریز: ۱٬۵۰۰٬۰۰۰ ریال\nمانده ۴۰۰ تومان") == 150000;
        assert Deposit.amount("deposit 100 IRT") == 100;
        assert Deposit.amount("credit: 15,400 IRR") == 1540;
        assert Deposit.amount("واریز ۲۵ تومان") == 25;
        assert Deposit.amount("deposit ۱۲۳ تومان\nOTP 123") == 0;
        assert Deposit.amount("واریز ۴۰ تومان رمز پویا ۱۲") == 0;
        assert Deposit.amount("debit 10 IRT") == 0;
        assert Deposit.amount("deposit 12.50 IRT") == 0;
        assert Deposit.amount("deposit 12 IRR") == 0;
        assert Deposit.amount("deposit 2 IRT credit 3 IRT") == 0;
        assert Deposit.allowed("BANK1،+9823","BANK1");
        assert !Deposit.allowed("BANK1","BANK");
        assert !Deposit.allowed(""," ");
        assert Deposit.endpoint("https://example.org/sub/").equals("https://example.org/sub/pay/deposit");
        for (String bad : new String[]{"http://example.org","https://user@example.org","https://example.org/?test"}) {
            try {Deposit.endpoint(bad); throw new AssertionError();}
            catch (IllegalArgumentException expected) {}
        }
        System.out.println("Deposit relay tests passed");
    }
}
