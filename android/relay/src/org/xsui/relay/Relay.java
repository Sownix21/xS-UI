package org.xsui.relay;

import android.content.Context;
import android.content.SharedPreferences;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.util.Base64;
import java.net.URL;
import java.security.KeyStore;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import javax.crypto.*;
import javax.crypto.spec.GCMParameterSpec;
import javax.net.ssl.HttpsURLConnection;

final class Relay {
    static final String KEY = "xs-pay-sms";
    static SharedPreferences prefs(Context c) { return c.getSharedPreferences(KEY, 0); }

    static SecretKey key() throws Exception {
        KeyStore store = KeyStore.getInstance("AndroidKeyStore");
        store.load(null);
        if (store.containsAlias(KEY)) return (SecretKey) store.getKey(KEY, null);
        KeyGenerator g = KeyGenerator.getInstance("AES", "AndroidKeyStore");
        g.init(new KeyGenParameterSpec.Builder(KEY, KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT)
            .setBlockModes("GCM").setEncryptionPaddings("NoPadding").build());
        return g.generateKey();
    }
    static void save(Context c, String address, String token, String senders) throws Exception {
        String url = Deposit.endpoint(address);
        SharedPreferences p = prefs(c);
        SharedPreferences.Editor change = p.edit();
        if (token.isEmpty()) {
            if (!url.equals(p.getString("url","")) || !p.contains("secret")) throw new IllegalArgumentException();
        } else {
            if (!token.matches("[!-~]{32,512}")) throw new IllegalArgumentException();
            Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
            cipher.init(Cipher.ENCRYPT_MODE, key());
            cipher.updateAAD(url.getBytes(StandardCharsets.UTF_8));
            change.putString("iv",Base64.encodeToString(cipher.getIV(),Base64.NO_WRAP))
                  .putString("secret",Base64.encodeToString(cipher.doFinal(token.getBytes(StandardCharsets.UTF_8)),Base64.NO_WRAP));
        }
        change.putString("url",url).putString("senders",senders).putBoolean("auto",false).apply();
    }

    static boolean send(Context c, long amount, boolean automatic) {
        if (amount <= 0) return false;
        SharedPreferences p = prefs(c);
        if (automatic && !p.getBoolean("auto",false)) return false;
        HttpsURLConnection conn = null;
        boolean matched = false;
        try {
            String url = Deposit.endpoint(p.getString("url",""));
            Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
            cipher.init(Cipher.DECRYPT_MODE, key(), new GCMParameterSpec(128,Base64.decode(p.getString("iv",""),0)));
            cipher.updateAAD(url.getBytes(StandardCharsets.UTF_8));
            byte[] token = cipher.doFinal(Base64.decode(p.getString("secret",""),0));
            conn = (HttpsURLConnection)new URL(url).openConnection();
            conn.setInstanceFollowRedirects(false);
            conn.setConnectTimeout(3000);
            conn.setReadTimeout(3500);
            conn.setRequestMethod("POST");
            conn.setDoOutput(true);
            conn.setRequestProperty("Content-Type","application/json");
            conn.setRequestProperty("Authorization","Bearer " + new String(token,StandardCharsets.UTF_8));
            byte[] content = ("{\"text\":\"deposit " + amount + " IRT\",\"event\":\"" + java.util.UUID.randomUUID() + "\"}").getBytes(StandardCharsets.UTF_8);
            try (OutputStream out = conn.getOutputStream()) { out.write(content); }
            matched = conn.getResponseCode() == 204;
        } catch (Exception ignored) {
            // No SMS content, token or URL in logs or retry storage.
        } finally {
            if (conn != null) conn.disconnect();
        }
        if (p.contains("secret"))
            p.edit().putLong("last",System.currentTimeMillis()).putBoolean("matched",matched).apply();
        return matched;
    }
}
