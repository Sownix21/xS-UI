package org.xsui.relay;

import android.Manifest;
import android.app.*;
import android.content.*;
import android.content.pm.PackageManager;
import android.graphics.*;
import android.graphics.drawable.GradientDrawable;
import android.os.Bundle;
import android.text.InputType;
import android.view.*;
import android.widget.*;
import java.util.*;

public final class MainActivity extends Activity {
    private final boolean fa = Locale.getDefault().getLanguage().equals("fa");
    private final int mint = 0xff80ebcb;
    private SharedPreferences prefs;
    private LinearLayout body;
    private EditText url, token, sender, sample;
    private TextView status;
    private Switch auto;
    private boolean loading;

    String s(String en, String persian) { return fa ? persian : en; }
    int dp(int val) { return Math.round(val * getResources().getDisplayMetrics().density); }
    <T extends View> T add(T view) {
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(-1,-2);
        lp.topMargin = dp(12);
        body.addView(view,lp);
        return view;
    }
    void shape(View v, int color) {
        GradientDrawable bg = new GradientDrawable();
        bg.setColor(color);
        bg.setCornerRadius(dp(18));
        v.setBackground(bg);
        v.setPadding(dp(16),dp(13),dp(16),dp(13));
    }
    TextView text(String str, int size) {
        TextView t = add(new TextView(this));
        t.setText(str);
        t.setTextSize(size);
        t.setTextColor(size >= 19 ? mint : 0xffd5e7ee);
        if (size >= 19) t.setTypeface(Typeface.DEFAULT_BOLD);
        return t;
    }
    EditText input(String label, String key) {
        EditText v = add(new EditText(this));
        v.setHint(label);
        v.setTextColor(Color.WHITE);
        v.setHintTextColor(0xffafbfcd);
        v.setTextDirection(View.TEXT_DIRECTION_LTR);
        v.setSaveEnabled(false);
        v.setImportantForAutofill(View.IMPORTANT_FOR_AUTOFILL_NO);
        v.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_FLAG_NO_SUGGESTIONS);
        if (key != null) v.setText(prefs.getString(key,""));
        shape(v,0xff203044);
        return v;
    }
    Button button(String label, View.OnClickListener action) {
        Button b = add(new Button(this));
        b.setText(label);
        b.setAllCaps(false);
        b.setTextColor(0xff10283a);
        b.setOnClickListener(action);
        shape(b,mint);
        return b;
    }
    void toast(String message) { Toast.makeText(this,message,Toast.LENGTH_LONG).show(); }
    @Override public void onCreate(Bundle state) {
        super.onCreate(state);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
        prefs = Relay.prefs(this);
        ScrollView root = new ScrollView(this);
        root.setBackgroundColor(0xff101c2c);
        root.setFitsSystemWindows(true);
        body = new LinearLayout(this);
        body.setPadding(dp(22),dp(22),dp(22),dp(48));
        body.setOrientation(LinearLayout.VERTICAL);
        root.addView(body);
        setContentView(root);
        text("xS-Pay Relay",30);
        text(s("Only the deposit amount in toman is sent to your panel. You still approve each transfer in xS-Pay.",
               "فقط مبلغ واریز به تومان برای پنل ارسال می‌شود. هر پرداخت را در پنل تأیید کنید."),16);
        text(s("1   Connect your panel","۱   اتصال به پنل"),21);
        text(s("Copy the HTTPS address and token from Settings → xS-Pay. Saving turns automatic matching off.",
               "نشانی HTTPS و توکن را از تنظیمات xS-Pay کپی کنید. ذخیره، حالت خودکار را خاموش می‌کند."),15);
        url = input("https://example.org/sub/pay/deposit","url");
        token = input(prefs.contains("secret") ? s("Token saved · leave blank to keep","توکن ذخیره شده · برای حفظ آن خالی بگذارید") : s("SMS token","توکن پیامک"),null);
        token.setInputType(InputType.TYPE_CLASS_TEXT | InputType.TYPE_TEXT_VARIATION_PASSWORD);
        text(s("Exact bank sender IDs, separated by commas. Include the country prefix if shown.",
               "شناسه‌های دقیق فرستنده بانک را با ویرگول جدا کنید. اگر پیش‌شماره دارد آن را بنویسید."),15);
        sender = input(s("Bank sender IDs","شناسه فرستنده بانک"),"senders");
        button(s("Save connection","ذخیره اتصال"),v->{
            try {
                Relay.save(this,url.getText().toString(),token.getText().toString().trim(),sender.getText().toString().trim());
                token.setText(""); token.setHint(s("Saved token","توکن ذخیره شد"));
                auto.setChecked(false);
                refresh();
                toast(s("Saved locally. Test with an open invoice.","ذخیره شد. با یک فاکتور باز آزمایش کنید."));
            } catch (Exception ex) { toast(s("Check HTTPS URL and token (32+ characters).","نشانی HTTPS و توکن حداقل ۳۲ کاراکتری را بررسی کنید.")); }
        });
        text(s("2   Match a deposit","۲   تطبیق واریز"),21);
        auto = add(new Switch(this));
        auto.setSaveEnabled(false);
        auto.setText(s("Automatic matching","تطبیق خودکار"));
        auto.setTextColor(Color.WHITE);
        auto.setMinHeight(dp(52));
        auto.setOnCheckedChangeListener((v,on)->{
            if (loading) return;
            prefs.edit().putBoolean("auto",false).apply();
            if (!on) return;
            auto.setChecked(false);
            if (!saved() || prefs.getString("senders","").isEmpty()) {
                toast(s("Save a bank sender first.","ابتدا فرستنده بانک را ذخیره کنید.")); return;
            }
            new AlertDialog.Builder(this).setTitle(auto.getText())
                .setMessage(s("Android delivers incoming SMS to the app. It filters by the saved senders on this phone and sends only matching deposit amounts to ",
                              "اندروید پیامک‌های جدید را در اختیار برنامه می‌گذارد. برنامه فقط مبلغ واریز فرستندگان ثبت‌شده را به این نشانی می‌فرستد: ")+prefs.getString("url",""))
                .setNegativeButton(android.R.string.cancel,null)
                .setPositiveButton(android.R.string.ok,(d,i)->{
                    if (permitted()) enable();
                    else requestPermissions(new String[]{Manifest.permission.RECEIVE_SMS},1);
                }).show();
        });
        status = text("",15);
        text(s("Manual mode works without SMS permission. Paste a deposit notice including the amount and currency.",
               "حالت دستی نیازی به مجوز ندارد. پیامک واریز شامل مبلغ و واحد پول را وارد کنید."),15);
        sample = input(s("Deposit notice","پیامک واریز"),null);
        sample.setSingleLine(false);
        sample.setMaxLines(5);
        sample.setTextDirection(View.TEXT_DIRECTION_FIRST_STRONG);
        button(s("Preview amount","پیش‌نمایش مبلغ"),v->{
            if (!saved()) { toast(s("Save the connection first.","ابتدا اتصال را ذخیره کنید.")); return; }
            long amount = Deposit.amount(sample.getText().toString());
            if (amount == 0) { toast(s("No unambiguous deposit found.","مبلغ واریز مشخص نیست.")); return; }
            new AlertDialog.Builder(this).setTitle(String.format(Locale.getDefault(),"%,d ",amount)+s("toman","تومان"))
                .setMessage(prefs.getString("url","")).setNegativeButton(android.R.string.cancel,null)
                .setPositiveButton(s("Send amount","ارسال مبلغ"),(d,i)->{
                    sample.setText("");
                    v.setEnabled(false);
                    new Thread(()->{
                        Relay.send(getApplicationContext(),amount,false);
                        runOnUiThread(()->{if (!isDestroyed()) {refresh();v.setEnabled(true);}});
                    }).start();
                }).show();
        });
        button(s("Disconnect and clear settings","قطع اتصال و پاک کردن تنظیمات"),v->{
            prefs.edit().clear().apply();
            recreate();
        }).setBackgroundTintList(android.content.res.ColorStateList.valueOf(0xffffb4ad));
    }

    boolean saved() {
        return prefs.contains("secret") && token.length()==0 &&
            sender.getText().toString().trim().equals(prefs.getString("senders","")) &&
            Deposit.endpoint(prefs.getString("url","")).equals(safeUrl());
    }
    String safeUrl() {
        try {return Deposit.endpoint(url.getText().toString());} catch (Exception e) {return "";}
    }
    boolean permitted() { return checkSelfPermission(Manifest.permission.RECEIVE_SMS)==PackageManager.PERMISSION_GRANTED; }
    void enable() { prefs.edit().putBoolean("auto",true).apply(); refresh(); }
    void refresh() {
        loading=true;
        if (!permitted()) prefs.edit().putBoolean("auto",false).apply();
        auto.setChecked(prefs.getBoolean("auto",false));
        loading=false;
        long last = prefs.getLong("last",0);
        status.setText(last == 0 ? s("No attempts yet","هنوز درخواستی ارسال نشده") :
            java.text.DateFormat.getDateTimeInstance().format(new Date(last))+" · "+
            (prefs.getBoolean("matched",false) ? s("Matched · check bank","تطبیق شد · بانک را بررسی کنید") :
                s("No match or connection error. Check invoice and token.","عدم تطبیق یا خطای اتصال. فاکتور و توکن را بررسی کنید.")));
    }
    @Override public void onResume() { super.onResume();refresh(); }
    @Override public void onRequestPermissionsResult(int code,String[] permissions,int[] results) {
        super.onRequestPermissionsResult(code,permissions,results);
        if (code==1 && permitted() && saved()) enable();
    }
}
