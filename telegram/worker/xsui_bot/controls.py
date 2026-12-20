"""Localized private-chat shortcuts. Inline callbacks still own individual actions."""
from telegram import ReplyKeyboardMarkup

_LABELS = {
    "home": ("🏠 Home", "🏠 خانه", "🏠 Главная", "🏠 首页"),
    "usage": ("📊 My plans", "📊 اشتراک‌ها", "📊 Подписки", "📊 我的订阅"),
    "clients": ("👥 Clients", "👥 کاربران", "👥 Клиенты", "👥 客户"),
    "ops": ("🖥 Operations", "🖥 مدیریت سرور", "🖥 Сервер", "🖥 运维"),
    "settings": ("⚙ Settings", "⚙ تنظیمات", "⚙ Настройки", "⚙ 设置"),
    "language": ("🌐 Language", "🌐 زبان", "🌐 Язык", "🌐 语言"),
    "pay": ("⭐ xS-Pay",) * 4,
    "guides": ("📖 Guides", "📖 راهنما", "📖 Инструкции", "📖 指南"),
    "left": ("Remaining", "باقی‌مانده", "Осталось", "剩余"),
    "quick": ("Quick actions", "دسترسی سریع", "Быстрые действия", "快捷操作"),
    "storefront": ("🛍 Storefront · New subscriptions", "🛍 فروشگاه · اشتراک جدید", "🛍 Магазин · Новая подписка", "🛍 商店 · 新订阅"),
    "web_methods": ("Available in your dashboard", "روش‌های موجود در داشبورد شما", "Доступно в личном кабинете", "个人面板可用方式"),
    "shop": ("🛍 Shop", "🛍 فروشگاه", "🛍 Магазин", "🛍 商店"),
    "support": ("Request sent. Keep your Telegram transaction ID.", "درخواست ثبت شد. شناسه تراکنش تلگرام را نگه دارید.", "Запрос отправлен. Сохраните номер операции Telegram.", "已发送请求，请保留 Telegram 交易编号。"),
    "offline": ("Payments unavailable. Try /pay again later.", "پرداخت در دسترس نیست. بعداً ‎/pay را امتحان کنید.", "Оплата недоступна. Повторите /pay позже.", "暂时无法支付，请稍后重试 /pay。"),
    "empty": ("No eligible offers.", "بسته‌ای برای شما موجود نیست.", "Нет подходящих тарифов.", "暂无可用方案。"),
    "new": ("New subscription", "اشتراک جدید", "Новая подписка", "新订阅"),
    "deposit": ("Wallet deposit", "شارژ کیف پول", "Пополнение", "钱包充值"),
    "renew": ("Renew and reset usage", "تمدید و صفر شدن مصرف", "Продлить и сбросить расход", "续费并重置用量"),
    "extra": ("Add-on", "بسته اضافه", "Дополнение", "加购"),
    "days": ("days", "روز", "дн.", "天"),
    "expired": ("Offer expired. Refresh with /pay.", "بسته منقضی شد. دوباره ‎/pay را بزنید.", "Предложение истекло. Обновите через /pay.", "方案已过期，请用 /pay 刷新。"),
    "waiting": ("Payment received. Delivery under review.", "پرداخت دریافت شد. تحویل در حال بررسی است.", "Платёж получен. Заказ проверяется.", "已收到付款，正在审核。"),
    "review": ("Check deposit", "بررسی واریز", "Проверить перевод", "核对入账"),
    "delivered": ("Delivered", "تحویل شد", "Выполнено", "已交付"),
    "rejected": ("Rejected", "رد شد", "Отклонено", "已拒绝"),
    "failed": ("Failed", "ناموفق", "Ошибка", "失败"),
    "paid": ("Paid · pending delivery", "پرداخت شده · منتظر تحویل", "Оплачено · ожидает выдачи", "已付款 · 待交付"),
    "toman": ("toman", "تومان", "томанов", "土曼"),
    "help": ("Payment support", "پشتیبانی پرداخت", "Помощь с оплатой", "支付支持"),
}
ACTIONS = ("home", "usage", "clients", "ops", "settings", "language", "pay", "guides", "shop")
SHORTCUTS = {label: key for key in ACTIONS for label in _LABELS[key]}


def label(language, key):
    return _LABELS[key][{"fa": 1, "ru": 2, "zh": 3}.get(language, 0)]


def keyboard(language, *, admin, assigned, stars, guides, sales):
    rows = [["home", "language"]]
    if admin:
        rows[:0] = [["clients", "ops"], ["settings", "usage"]]
    elif assigned:
        rows.insert(0, ["usage"])
    extras = [key for key, enabled in (("shop", sales), ("pay", stars), ("guides", guides)) if enabled]
    for key in extras:
        if len(rows) == 1 or len(rows[-2]) == 2:
            rows.insert(-1, [key])
        else:
            rows[-2].append(key)
    return ReplyKeyboardMarkup([[label(language, key) for key in row] for row in rows],
                               resize_keyboard=True, is_persistent=True,
                               input_field_placeholder=label(language, "quick"))
