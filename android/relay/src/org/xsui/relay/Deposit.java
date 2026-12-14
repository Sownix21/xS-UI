package org.xsui.relay;

import java.net.URI;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

// A deposit hint carries a whole toman amount. Never send message bodies or sender IDs.
final class Deposit {
    private static final Pattern SENSITIVE = Pattern.compile(
        "رمز|کد\\s*(?:تأیید|تایید|ورود|فعال)|یک.?بار|برداشت|خرید|otp|password|passcode|code|withdraw|debit|purchase",
        Pattern.CASE_INSENSITIVE);
    private static final Pattern CREDIT = Pattern.compile(
        "(?:واریز|دریافت|deposit|credit|(?:^|\\s)\\+)[^0-9+\\-]{0,20}([0-9][0-9,]*)\\s*(ریال|تومان|irr|irt)(?![a-z])",
        Pattern.CASE_INSENSITIVE);

    static long amount(String body) {
        if (body == null || body.length() > 4096 || SENSITIVE.matcher(body).find()) return 0;
        StringBuilder text = new StringBuilder();
        for (char c : body.toCharArray()) {
            int digit = Character.digit(c, 10);
            text.append(digit >= 0 ? (char)('0'+digit) : c == '٬' ? ',' : c);
        }
        Matcher m = CREDIT.matcher(text);
        if (!m.find()) return 0;
        String number = m.group(1), unit = m.group(2);
        if (m.find() || !number.matches("[0-9]{1,13}|[0-9]{1,3}(,[0-9]{3}){1,4}")) return 0;
        long value = Long.parseLong(number.replace(",", ""));
        if ("ریال".equals(unit) || "irr".equalsIgnoreCase(unit)) {
            if (value % 10 != 0) return 0;
            value /= 10;
        }
        return value <= 100000000000L ? value : 0;
    }

    static boolean allowed(String list, String sender) {
        if (sender == null || sender.trim().isEmpty()) return false;
        for (String id : list.split("[,،\\n]"))
            if (id.trim().equals(sender)) return true;
        return false;
    }

    static String endpoint(String input) {
        URI u = URI.create(input.trim());
        if (!"https".equalsIgnoreCase(u.getScheme()) || u.getHost() == null ||
            u.getUserInfo() != null || u.getQuery() != null || u.getFragment() != null)
            throw new IllegalArgumentException();
        String url = u.toASCIIString().replaceAll("/+$", "");
        return url.endsWith("/pay/deposit") ? url : url + "/pay/deposit";
    }
}
