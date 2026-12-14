package org.xsui.relay;

import android.content.*;
import android.provider.Telephony;
import android.telephony.SmsMessage;

public final class DepositReceiver extends BroadcastReceiver {
    @Override public void onReceive(Context context, Intent intent) {
        if (!Telephony.Sms.Intents.SMS_RECEIVED_ACTION.equals(intent.getAction())) return;
        SharedPreferences p = Relay.prefs(context);
        if (!p.getBoolean("auto",false)) return;
        String sender = null;
        StringBuilder text = new StringBuilder();
        SmsMessage[] parts = Telephony.Sms.Intents.getMessagesFromIntent(intent);
        if (parts == null) return;
        for (SmsMessage part : parts) {
            if (part == null || part.getMessageBody() == null) return;
            String id = part.getOriginatingAddress();
            if (!Deposit.allowed(p.getString("senders",""),id) || (sender != null && !sender.equals(id))) return;
            sender = id;
            text.append(part.getMessageBody());
        }
        long amount = Deposit.amount(text.toString());
        if (amount == 0) return;
        PendingResult result = goAsync();
        new Thread(() -> {
            try { Relay.send(context, amount, true); } finally { result.finish(); }
        }).start();
    }
}
