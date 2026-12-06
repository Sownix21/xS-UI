#!/bin/bash

red='\033[0;31m'
green='\033[0;32m'
yellow='\033[0;33m'
plain='\033[0m'

cur_dir=$(pwd)

#############################################
# Localization
#
# The installer speaks the six languages of the panel UI:
#   en (default), fa, ru, vi, zhcn, zhtw
# Pick one with the XSUI_LANG environment variable, e.g.
#   XSUI_LANG=fa bash <(curl -Ls .../install.sh)
# When XSUI_LANG is unset the system $LANG is used as a hint.
#
# Messages are stored in flat variables (MSG_<lang>_<key>) and read through
# indirect expansion so the script also works on the older bash 3.2.
#############################################

detect_lang() {
    local l="${XSUI_LANG-${SUI_LANG:-}}"
    if [[ -z "$l" ]]; then
        case "${LANG:-}" in
        fa*) l=fa ;;
        ru*) l=ru ;;
        vi*) l=vi ;;
        zh_TW* | zh_HK* | zh-TW*) l=zhtw ;;
        zh*) l=zhcn ;;
        *) l=en ;;
        esac
    fi
    case "$l" in
    fa | ru | vi | zhcn | zhtw | en) ;;
    zh-cn | zh_cn | zhCN) l=zhcn ;;
    zh-tw | zh_tw | zhTW) l=zhtw ;;
    *) l=en ;;
    esac
    echo "$l"
}
lang=$(detect_lang)

# d <lang> <key> <text> — define a localized message.
d() { eval "MSG_${1}_${2}=\$3"; }

d en root_err "Please run this script with root privilege"
d en os_fail "Failed to check the system OS, please contact the author!"
d en os_release "The OS release is:"
d en unsupported_arch "Unsupported CPU architecture!"
d en installing_base "Installing required packages..."
d en migrating "Migration..."
d en finished_modify "Install/update finished! For security it's recommended to modify panel settings"
d en ask_modify "Do you want to continue with the modification [y/n]? "
d en enter_port "Enter the panel port (leave blank for existing/default value):"
d en enter_path "Enter the panel path (leave blank for existing/default value):"
d en enter_subport "Enter the subscription port (leave blank for existing/default value):"
d en enter_subpath "Enter the subscription path (leave blank for existing/default value):"
d en initializing "Initializing, please wait..."
d en ask_admin "Do you want to change admin credentials [y/n]? "
d en set_user "Please set up your username: "
d en set_pass "Please set up your password: "
d en checksum_ok "Checksum verified."
d en checksum_fail "Checksum does NOT match. The download may be corrupt or tampered with. Aborting."
d en checksum_unusable "SHA256SUMS could not be used to verify the download (missing entry, empty file or no sha256sum). Aborting."
d en sums_fetch_fail "Failed to download SHA256SUMS for this release. Aborting."
d en creds_empty "Username and password can not be empty."
d en creds_failed "Failed to set the admin credentials."
d en current_creds "Your current admin credentials:"
d en cancelled "cancel..."
d en fresh_random "this is a fresh installation, will generate random login info for security concerns:"
d en forgot_info "if you forgot your login info, you can type xS-UI for configuration menu"
d en upgrade_keep "this is your upgrade, will keep old settings. If you forgot your login info, you can type xS-UI for configuration menu"
d en stopping_singbox "Stopping sing-box service..."
d en bin_exists "directory exists yet! Please check the content and delete it manually after migration"
d en got_version "Got xS-UI latest version: %s, beginning the installation..."
d en fetch_fail "Failed to fetch xS-UI version, it maybe due to Github API restrictions, please try it later"
d en download_fail "Downloading xS-UI failed, please be sure that your server can access Github"
d en begin_install "Beginning the install xS-UI v%s"
d en download_ver_fail "download xS-UI v%s failed, please check the version exists"
d en extract_fail "Extracting xS-UI failed, the archive may be corrupt or the disk is full"
d en broken_bin "The installed xS-UI binary does not run, the installation is incomplete"
d en install_finished "installation finished, it is up and running now..."
d en access_panel "You may access the Panel with following URL(s):"
d en executing "Executing..."

d fa root_err "لطفاً این اسکریپت را با دسترسی root اجرا کنید"
d fa os_fail "تشخیص سیستم عامل ناموفق بود، لطفاً با سازنده تماس بگیرید!"
d fa os_release "نسخهٔ سیستم عامل:"
d fa unsupported_arch "معماری پردازنده پشتیبانی نمی شود!"
d fa installing_base "در حال نصب پکیج های موردنیاز..."
d fa migrating "در حال مهاجرت پایگاه داده..."
d fa finished_modify "نصب/به روزرسانی به پایان رسید! برای امنیت بهتر است تنظیمات پنل را تغییر دهید"
d fa ask_modify "آیا می خواهید تنظیمات را تغییر دهید [y/n]؟ "
d fa enter_port "پورت پنل را وارد کنید (برای مقدار فعلی/پیش فرض خالی بگذارید):"
d fa enter_path "مسیر پنل را وارد کنید (برای مقدار فعلی/پیش فرض خالی بگذارید):"
d fa enter_subport "پورت اشتراک (subscription) را وارد کنید (برای مقدار فعلی/پیش فرض خالی بگذارید):"
d fa enter_subpath "مسیر اشتراک (subscription) را وارد کنید (برای مقدار فعلی/پیش فرض خالی بگذارید):"
d fa initializing "در حال آماده سازی، لطفاً صبر کنید..."
d fa ask_admin "آیا می خواهید نام کاربری و رمز ادمین را تغییر دهید [y/n]؟ "
d fa set_user "نام کاربری خود را وارد کنید: "
d fa set_pass "رمز عبور خود را وارد کنید: "
d fa checksum_ok "صحت فایل تایید شد."
d fa checksum_fail "مقدار checksum مطابقت ندارد. فایل دانلودشده خراب یا دستکاری شده است. عملیات متوقف شد."
d fa checksum_unusable "امکان بررسی فایل دانلودشده با SHA256SUMS نبود (ورودی ناموجود، فایل خالی یا نبودن sha256sum). عملیات متوقف شد."
d fa sums_fetch_fail "دانلود فایل SHA256SUMS این نسخه ناموفق بود. عملیات متوقف شد."
d fa creds_empty "نام کاربری و رمز عبور نمی‌توانند خالی باشند."
d fa creds_failed "تنظیم نام کاربری و رمز ادمین ناموفق بود."
d fa current_creds "اطلاعات ورود ادمین فعلی شما:"
d fa cancelled "لغو شد..."
d fa fresh_random "این یک نصب تازه است؛ برای امنیت، اطلاعات ورود تصادفی ساخته می شود:"
d fa forgot_info "اگر اطلاعات ورود را فراموش کردید، دستور xS-UI را برای منوی تنظیمات اجرا کنید"
d fa upgrade_keep "این یک ارتقا است و تنظیمات قبلی حفظ می شود. اگر اطلاعات ورود را فراموش کردید، دستور xS-UI را برای منوی تنظیمات اجرا کنید"
d fa stopping_singbox "در حال متوقف کردن سرویس sing-box..."
d fa bin_exists "پوشه هنوز وجود دارد! لطفاً محتوای آن را بررسی و پس از مهاجرت به صورت دستی حذف کنید"
d fa got_version "آخرین نسخهٔ xS-UI دریافت شد: %s، شروع نصب..."
d fa fetch_fail "دریافت نسخهٔ xS-UI ناموفق بود؛ ممکن است به دلیل محدودیت های Github API باشد، بعداً دوباره تلاش کنید"
d fa download_fail "دانلود xS-UI ناموفق بود؛ مطمئن شوید سرور شما به Github دسترسی دارد"
d fa begin_install "شروع نصب xS-UI نسخهٔ v%s"
d fa download_ver_fail "دانلود xS-UI نسخهٔ v%s ناموفق بود؛ لطفاً از وجود این نسخه مطمئن شوید"
d fa extract_fail "استخراج xS-UI ناموفق بود؛ ممکن است فایل خراب باشد یا فضای دیسک پر باشد"
d fa broken_bin "باینری نصب‌شدهٔ xS-UI اجرا نمی‌شود؛ نصب ناقص است"
d fa install_finished "نصب به پایان رسید و هم اکنون در حال اجراست..."
d fa access_panel "می توانید از طریق آدرس (های) زیر به پنل دسترسی داشته باشید:"
d fa executing "در حال اجرا..."

d ru root_err "Пожалуйста, запустите этот скрипт с правами root"
d ru os_fail "Не удалось определить ОС, пожалуйста, свяжитесь с автором!"
d ru os_release "Версия ОС:"
d ru unsupported_arch "Неподдерживаемая архитектура процессора!"
d ru installing_base "Установка необходимых пакетов..."
d ru migrating "Миграция..."
d ru finished_modify "Установка/обновление завершено! В целях безопасности рекомендуется изменить настройки панели"
d ru ask_modify "Хотите изменить настройки [y/n]? "
d ru enter_port "Введите порт панели (оставьте пустым для текущего/значения по умолчанию):"
d ru enter_path "Введите путь панели (оставьте пустым для текущего/значения по умолчанию):"
d ru enter_subport "Введите порт подписки (оставьте пустым для текущего/значения по умолчанию):"
d ru enter_subpath "Введите путь подписки (оставьте пустым для текущего/значения по умолчанию):"
d ru initializing "Инициализация, пожалуйста, подождите..."
d ru ask_admin "Хотите изменить учётные данные администратора [y/n]? "
d ru set_user "Задайте имя пользователя: "
d ru set_pass "Задайте пароль: "
d ru checksum_ok "Контрольная сумма проверена."
d ru checksum_fail "Контрольная сумма не совпадает. Файл повреждён или подменён. Прерывание."
d ru checksum_unusable "Не удалось проверить загрузку по SHA256SUMS (нет записи, пустой файл или нет sha256sum). Прерывание."
d ru sums_fetch_fail "Не удалось загрузить SHA256SUMS для этого релиза. Прерывание."
d ru creds_empty "Имя пользователя и пароль не могут быть пустыми."
d ru creds_failed "Не удалось задать учётные данные администратора."
d ru current_creds "Ваши текущие учётные данные администратора:"
d ru cancelled "отмена..."
d ru fresh_random "это новая установка, в целях безопасности будут сгенерированы случайные данные для входа:"
d ru forgot_info "если вы забыли данные для входа, введите xS-UI для меню настроек"
d ru upgrade_keep "это обновление, старые настройки сохранятся. Если вы забыли данные для входа, введите xS-UI для меню настроек"
d ru stopping_singbox "Остановка службы sing-box..."
d ru bin_exists "каталог всё ещё существует! Проверьте содержимое и удалите его вручную после миграции"
d ru got_version "Получена последняя версия xS-UI: %s, начинается установка..."
d ru fetch_fail "Не удалось получить версию xS-UI, возможно из-за ограничений Github API, попробуйте позже"
d ru download_fail "Не удалось загрузить xS-UI, убедитесь, что ваш сервер имеет доступ к Github"
d ru begin_install "Начинается установка xS-UI v%s"
d ru download_ver_fail "загрузка xS-UI v%s не удалась, проверьте существование этой версии"
d ru extract_fail "Не удалось распаковать xS-UI: архив повреждён или на диске нет места"
d ru broken_bin "Установленный файл xS-UI не запускается, установка неполная"
d ru install_finished "установка завершена, панель запущена и работает..."
d ru access_panel "Вы можете получить доступ к панели по следующим URL:"
d ru executing "Выполнение..."

d vi root_err "Vui lòng chạy tập lệnh này với quyền root"
d vi os_fail "Không thể xác định hệ điều hành, vui lòng liên hệ tác giả!"
d vi os_release "Phiên bản hệ điều hành:"
d vi unsupported_arch "Kiến trúc CPU không được hỗ trợ!"
d vi installing_base "Đang cài đặt các gói cần thiết..."
d vi migrating "Đang di trú..."
d vi finished_modify "Cài đặt/cập nhật hoàn tất! Vì bảo mật, bạn nên chỉnh sửa cài đặt bảng điều khiển"
d vi ask_modify "Bạn có muốn tiếp tục chỉnh sửa [y/n]? "
d vi enter_port "Nhập cổng bảng điều khiển (để trống để giữ giá trị hiện tại/mặc định):"
d vi enter_path "Nhập đường dẫn bảng điều khiển (để trống để giữ giá trị hiện tại/mặc định):"
d vi enter_subport "Nhập cổng subscription (để trống để giữ giá trị hiện tại/mặc định):"
d vi enter_subpath "Nhập đường dẫn subscription (để trống để giữ giá trị hiện tại/mặc định):"
d vi initializing "Đang khởi tạo, vui lòng đợi..."
d vi ask_admin "Bạn có muốn thay đổi thông tin đăng nhập quản trị [y/n]? "
d vi set_user "Vui lòng đặt tên người dùng: "
d vi set_pass "Vui lòng đặt mật khẩu: "
d vi checksum_ok "Đã xác minh checksum."
d vi checksum_fail "Checksum KHÔNG khớp. Tệp tải về có thể bị hỏng hoặc bị can thiệp. Đang hủy."
d vi checksum_unusable "Không thể dùng SHA256SUMS để xác minh tệp tải về (thiếu mục, tệp rỗng hoặc không có sha256sum). Đang hủy."
d vi sums_fetch_fail "Không tải được SHA256SUMS của bản phát hành này. Đang hủy."
d vi creds_empty "Tên đăng nhập và mật khẩu không được để trống."
d vi creds_failed "Không thể đặt thông tin đăng nhập quản trị."
d vi current_creds "Thông tin đăng nhập quản trị hiện tại của bạn:"
d vi cancelled "đã hủy..."
d vi fresh_random "đây là cài đặt mới, sẽ tạo thông tin đăng nhập ngẫu nhiên vì lý do bảo mật:"
d vi forgot_info "nếu bạn quên thông tin đăng nhập, hãy gõ xS-UI để mở menu cấu hình"
d vi upgrade_keep "đây là bản nâng cấp, cài đặt cũ sẽ được giữ lại. Nếu quên thông tin đăng nhập, hãy gõ xS-UI để mở menu cấu hình"
d vi stopping_singbox "Đang dừng dịch vụ sing-box..."
d vi bin_exists "thư mục vẫn tồn tại! Vui lòng kiểm tra nội dung và xóa thủ công sau khi di trú"
d vi got_version "Đã lấy phiên bản xS-UI mới nhất: %s, bắt đầu cài đặt..."
d vi fetch_fail "Không thể lấy phiên bản xS-UI, có thể do giới hạn của Github API, vui lòng thử lại sau"
d vi download_fail "Tải xS-UI thất bại, hãy chắc chắn máy chủ của bạn có thể truy cập Github"
d vi begin_install "Bắt đầu cài đặt xS-UI v%s"
d vi download_ver_fail "tải xS-UI v%s thất bại, vui lòng kiểm tra phiên bản có tồn tại không"
d vi extract_fail "Giải nén xS-UI thất bại, tệp có thể bị hỏng hoặc đĩa đã đầy"
d vi broken_bin "Tệp xS-UI đã cài đặt không chạy được, quá trình cài đặt chưa hoàn tất"
d vi install_finished "cài đặt hoàn tất, hiện đang chạy..."
d vi access_panel "Bạn có thể truy cập bảng điều khiển qua (các) URL sau:"
d vi executing "Đang thực thi..."

d zhcn root_err "请使用 root 权限运行此脚本"
d zhcn os_fail "无法检测系统操作系统，请联系作者！"
d zhcn os_release "操作系统版本："
d zhcn unsupported_arch "不支持的 CPU 架构！"
d zhcn installing_base "正在安装所需软件包..."
d zhcn migrating "正在迁移..."
d zhcn finished_modify "安装/更新完成！为了安全，建议修改面板设置"
d zhcn ask_modify "是否继续修改设置 [y/n]？ "
d zhcn enter_port "请输入面板端口（留空则使用现有/默认值）："
d zhcn enter_path "请输入面板路径（留空则使用现有/默认值）："
d zhcn enter_subport "请输入订阅端口（留空则使用现有/默认值）："
d zhcn enter_subpath "请输入订阅路径（留空则使用现有/默认值）："
d zhcn initializing "正在初始化，请稍候..."
d zhcn ask_admin "是否修改管理员账号密码 [y/n]？ "
d zhcn set_user "请设置您的用户名： "
d zhcn set_pass "请设置您的密码： "
d zhcn checksum_ok "校验和已验证。"
d zhcn checksum_fail "校验和不匹配，下载文件可能已损坏或被篡改。已中止。"
d zhcn checksum_unusable "无法使用 SHA256SUMS 验证下载文件（缺少条目、文件为空或缺少 sha256sum）。已中止。"
d zhcn sums_fetch_fail "下载此版本的 SHA256SUMS 失败。已中止。"
d zhcn creds_empty "用户名和密码不能为空。"
d zhcn creds_failed "设置管理员账号密码失败。"
d zhcn current_creds "您当前的管理员登录信息："
d zhcn cancelled "已取消..."
d zhcn fresh_random "这是全新安装，为了安全将生成随机登录信息："
d zhcn forgot_info "如果忘记登录信息，可以输入 xS-UI 打开配置菜单"
d zhcn upgrade_keep "这是升级，将保留旧设置。如果忘记登录信息，可以输入 xS-UI 打开配置菜单"
d zhcn stopping_singbox "正在停止 sing-box 服务..."
d zhcn bin_exists "目录仍然存在！请检查内容并在迁移后手动删除"
d zhcn got_version "已获取 xS-UI 最新版本：%s，开始安装..."
d zhcn fetch_fail "获取 xS-UI 版本失败，可能是由于 Github API 限制，请稍后再试"
d zhcn download_fail "下载 xS-UI 失败，请确保您的服务器可以访问 Github"
d zhcn begin_install "开始安装 xS-UI v%s"
d zhcn download_ver_fail "下载 xS-UI v%s 失败，请检查该版本是否存在"
d zhcn extract_fail "解压 xS-UI 失败，压缩包可能已损坏或磁盘空间不足"
d zhcn broken_bin "已安装的 xS-UI 程序无法运行，安装不完整"
d zhcn install_finished "安装完成，现已运行..."
d zhcn access_panel "您可以通过以下 URL 访问面板："
d zhcn executing "正在执行..."

d zhtw root_err "請使用 root 權限執行此腳本"
d zhtw os_fail "無法偵測系統作業系統，請聯絡作者！"
d zhtw os_release "作業系統版本："
d zhtw unsupported_arch "不支援的 CPU 架構！"
d zhtw installing_base "正在安裝所需套件..."
d zhtw migrating "正在遷移..."
d zhtw finished_modify "安裝/更新完成！為了安全，建議修改面板設定"
d zhtw ask_modify "是否繼續修改設定 [y/n]？ "
d zhtw enter_port "請輸入面板連接埠（留空則使用現有/預設值）："
d zhtw enter_path "請輸入面板路徑（留空則使用現有/預設值）："
d zhtw enter_subport "請輸入訂閱連接埠（留空則使用現有/預設值）："
d zhtw enter_subpath "請輸入訂閱路徑（留空則使用現有/預設值）："
d zhtw initializing "正在初始化，請稍候..."
d zhtw ask_admin "是否修改管理員帳號密碼 [y/n]？ "
d zhtw set_user "請設定您的使用者名稱： "
d zhtw set_pass "請設定您的密碼： "
d zhtw checksum_ok "校驗和已驗證。"
d zhtw checksum_fail "校驗和不相符，下載檔案可能已損毀或被竄改。已中止。"
d zhtw checksum_unusable "無法使用 SHA256SUMS 驗證下載檔案（缺少項目、檔案為空或缺少 sha256sum）。已中止。"
d zhtw sums_fetch_fail "下載此版本的 SHA256SUMS 失敗。已中止。"
d zhtw creds_empty "使用者名稱與密碼不能為空。"
d zhtw creds_failed "設定管理員帳號密碼失敗。"
d zhtw current_creds "您目前的管理員登入資訊："
d zhtw cancelled "已取消..."
d zhtw fresh_random "這是全新安裝，為了安全將產生隨機登入資訊："
d zhtw forgot_info "如果忘記登入資訊，可以輸入 xS-UI 開啟設定選單"
d zhtw upgrade_keep "這是升級，將保留舊設定。如果忘記登入資訊，可以輸入 xS-UI 開啟設定選單"
d zhtw stopping_singbox "正在停止 sing-box 服務..."
d zhtw bin_exists "目錄仍然存在！請檢查內容並在遷移後手動刪除"
d zhtw got_version "已取得 xS-UI 最新版本：%s，開始安裝..."
d zhtw fetch_fail "取得 xS-UI 版本失敗，可能是由於 Github API 限制，請稍後再試"
d zhtw download_fail "下載 xS-UI 失敗，請確保您的伺服器可以存取 Github"
d zhtw begin_install "開始安裝 xS-UI v%s"
d zhtw download_ver_fail "下載 xS-UI v%s 失敗，請檢查該版本是否存在"
d zhtw extract_fail "解壓 xS-UI 失敗，壓縮檔可能已損毀或磁碟空間不足"
d zhtw broken_bin "已安裝的 xS-UI 程式無法執行，安裝不完整"
d zhtw install_finished "安裝完成，現已執行..."
d zhtw access_panel "您可以透過以下 URL 存取面板："
d zhtw executing "正在執行..."

# t <key> — return the localized message, falling back to English.
t() {
    local var="MSG_${lang}_$1"
    local val="${!var}"
    if [[ -z "$val" ]]; then
        var="MSG_en_$1"
        val="${!var}"
    fi
    printf '%s' "$val"
}

# check root
[[ $EUID -ne 0 ]] && echo -e "${red}$(t root_err)${plain}\n" && exit 1

# Check OS and set release variable
if [[ -f /etc/os-release ]]; then
    source /etc/os-release
    release=$ID
elif [[ -f /usr/lib/os-release ]]; then
    source /usr/lib/os-release
    release=$ID
else
    echo -e "${red}$(t os_fail)${plain}" >&2
    exit 1
fi
echo -e "$(t os_release) $release"

# Detect the init system (systemd vs OpenRC used by Alpine)
if [[ "$release" == "alpine" ]]; then
    init_system="openrc"
elif command -v systemctl >/dev/null 2>&1 && [[ -d /run/systemd/system ]]; then
    init_system="systemd"
elif command -v rc-service >/dev/null 2>&1; then
    init_system="openrc"
else
    init_system="systemd"
fi

arch() {
    case "$(uname -m)" in
    x86_64 | x64 | amd64) echo 'amd64' ;;
    i*86 | x86) echo '386' ;;
    armv8* | armv8 | arm64 | aarch64) echo 'arm64' ;;
    armv7* | armv7 | arm) echo 'armv7' ;;
    armv6* | armv6) echo 'armv6' ;;
    armv5* | armv5) echo 'armv5' ;;
    s390x) echo 's390x' ;;
    *) echo -e "${green}$(t unsupported_arch)${plain}" && rm -f install.sh && exit 1 ;;
    esac
}

echo "arch: $(arch)"

install_base() {
    echo -e "${yellow}$(t installing_base)${plain}"
    case "${release}" in
    centos | almalinux | rocky | oracle)
        yum -y update && yum install -y -q wget curl tar python3 python3-pip
        ;;
    fedora | rhel)
        dnf -y update && dnf install -y -q wget curl tar python3 python3-pip
        ;;
    arch | manjaro | parch)
        pacman -Syu && pacman -Syu --noconfirm wget curl tar python python-pip
        ;;
    opensuse-tumbleweed)
        zypper refresh && zypper -q install -y wget curl tar python3 python3-pip
        ;;
    alpine)
        # Alpine uses apk and OpenRC; bash is needed for the xS-UI menu script.
        apk update && apk add --no-cache wget curl tar bash openrc python3 py3-pip
        ;;
    *)
        apt-get update && apt-get install -y -q wget curl tar python3 python3-venv
        ;;
    esac
}

# Write an OpenRC service definition (Alpine and other OpenRC systems).
install_openrc_service() {
    cat >/etc/init.d/xS-UI <<'EOF'
#!/sbin/openrc-run

description="xS-UI Service"
command="/usr/local/xS-UI/xS-UI"
command_background=true
directory="/usr/local/xS-UI"
pidfile="/run/xS-UI.pid"
output_log="/var/log/xS-UI.log"
error_log="/var/log/xS-UI.log"
respawn_delay=10
supervisor=supervise-daemon

depend() {
    need localmount
    use net dns logger firewall
    after net firewall
}
EOF
    chmod +x /etc/init.d/xS-UI
}

set_installed_admin() {
    local user="$1" binary=/usr/local/xS-UI/xS-UI
    if "$binary" admin -h 2>&1 | grep -F -- '-password-stdin' >/dev/null; then
        "$binary" admin -username "$user" -password-stdin
        return
    fi
    # Pre-signing releases understand bcrypt but only accept cleartext through argv.
    # Initialise their own schema, then replace the first admin in one transaction.
    "$binary" admin -show </dev/null >/dev/null || return 1
    local db="$db_folder/xS-UI.db"
    [[ -f "$db" ]] || db="$db_folder/xS-SUI.db"
    [[ -f "$db" ]] || db="$db_folder/s-ui.db"
    [[ -f "$db" ]] || return 1
    python3 -c '
import os, sqlite3, sys
password = sys.stdin.buffer.readline().rstrip(b"\n")
if not 0 < len(password) <= 72:
    sys.exit("Administrator password must be between 1 and 72 bytes.")
try:
    import bcrypt
    digest = bcrypt.hashpw(password, bcrypt.gensalt()).decode()
except ImportError:
    try:
        import crypt
        digest = crypt.crypt(password.decode(), crypt.mksalt(crypt.METHOD_BLOWFISH))
    except (ImportError, AttributeError):
        sys.exit("Install python3-bcrypt to configure an administrator on this older release.")
if not digest or not digest.startswith(("$2a$", "$2b$", "$2y$")):
    sys.exit("Could not hash administrator password.")
with sqlite3.connect(sys.argv[1]) as db:
    result = db.execute("UPDATE users SET username=?,password=? WHERE id=(SELECT min(id) FROM users)", (sys.argv[2], digest))
    if result.rowcount != 1:
        sys.exit("Administrator account not initialised.")
' "$db" "$user"
}

config_after_install() {
    local db_folder="${XSUI_DB_FOLDER-${SUI_DB_FOLDER:-}}"
    db_folder="${db_folder:-/usr/local/xS-UI/db}"
    local fresh_install=true
    if [[ -f "$db_folder/xS-UI.db" || -f "$db_folder/xS-SUI.db" || -f "$db_folder/s-ui.db" ]]; then
        fresh_install=false
    fi
    echo -e "${yellow}$(t migrating)${plain}"
    /usr/local/xS-UI/xS-UI migrate

    echo -e "${yellow}$(t finished_modify)${plain}"
    read -r -p "$(t ask_modify)" config_confirm
    if [[ "${config_confirm}" == "y" || "${config_confirm}" == "Y" ]]; then
        echo -e "${yellow}$(t enter_port)${plain}"
        read -r config_port
        echo -e "${yellow}$(t enter_path)${plain}"
        read -r config_path

        # Sub configuration
        echo -e "${yellow}$(t enter_subport)${plain}"
        read -r config_subPort
        echo -e "${yellow}$(t enter_subpath)${plain}"
        read -r config_subPath

        # Set configs
        echo -e "${yellow}$(t initializing)${plain}"
        params=()
        [ -z "$config_port" ] || params+=(-port "$config_port")
        [ -z "$config_path" ] || params+=(-path "$config_path")
        [ -z "$config_subPort" ] || params+=(-subPort "$config_subPort")
        [ -z "$config_subPath" ] || params+=(-subPath "$config_subPath")
        /usr/local/xS-UI/xS-UI setting "${params[@]}"

        read -r -p "$(t ask_admin)" admin_confirm
        if [[ "${admin_confirm}" == "y" || "${admin_confirm}" == "Y" ]]; then
            # First admin credentials. -s so the password does not end up on
            # screen or in the scrollback of a shared terminal.
            read -r -p "$(t set_user)" config_account
            read -r -s -p "$(t set_pass)" config_password
            echo

            # Both have to be non-empty. Passing an empty -password used to
            # store the hash of "", which authenticates anyone who submits an
            # empty password.
            if [[ -z "$config_account" || -z "$config_password" ]]; then
                echo -e "${red}$(t creds_empty)${plain}"
                exit 1
            fi

            # Set credentials
            echo -e "${yellow}$(t initializing)${plain}"
            if ! printf '%s\n' "${config_password}" | set_installed_admin "${config_account}"; then
                echo -e "${red}$(t creds_failed)${plain}"
                exit 1
            fi
        else
            echo -e "${yellow}$(t current_creds)${plain}"
            /usr/local/xS-UI/xS-UI admin -show
        fi
    else
        echo -e "${red}$(t cancelled)${plain}"
        if [[ "$fresh_install" == true ]]; then
            local usernameTemp=$(head -c 6 /dev/urandom | base64)
            local passwordTemp=$(head -c 18 /dev/urandom | base64)
            echo -e "$(t fresh_random)"
            echo -e "###############################################"
            echo -e "${green}username:${usernameTemp}${plain}"
            echo -e "${green}password:${passwordTemp}${plain}"
            echo -e "###############################################"
            echo -e "${red}$(t forgot_info)${plain}"
            if ! printf '%s\n' "${passwordTemp}" | set_installed_admin "${usernameTemp}"; then
                echo -e "${red}$(t creds_failed)${plain}"
                exit 1
            fi
        else
            echo -e "${red}$(t upgrade_keep)${plain}"
        fi
    fi
}

prepare_services() {
    if [[ "${init_system}" == "systemd" ]]; then
        if [[ -f "/etc/systemd/system/sing-box.service" ]]; then
            echo -e "${yellow}$(t stopping_singbox)${plain}"
            systemctl stop sing-box
            rm -f /usr/local/xS-UI/bin/sing-box /usr/local/xS-UI/bin/runSingbox.sh /usr/local/xS-UI/bin/signal
        fi
    fi
    if [[ -e "/usr/local/xS-UI/bin" ]]; then
        echo -e "###############################################################"
        echo -e "${green}/usr/local/xS-UI/bin${red} $(t bin_exists)${plain}"
        echo -e "###############################################################"
    fi
    if [[ "${init_system}" == "systemd" ]]; then
        systemctl daemon-reload
    fi
}

# fetch downloads $1 to $2. --show-progress is wget 1.16+, and older wget
# (CentOS 7) rejects the whole command over it. -q also hides why a download
# failed, so on failure curl retries and prints the reason (TLS, DNS, 404).
fetch() {
    local opts=(-q)
    wget --help 2>&1 | grep -q -- '--show-progress' && opts+=(--show-progress)
    wget "${opts[@]}" -O "$2" "$1" && return 0
    curl -fL --progress-bar -o "$2" "$1"
}

# verify_checksum checks the downloaded archive against the SHA256SUMS file the
# release publishes. Every way of not being able to check -- an empty file, no
# entry for the archive, no sha256sum -- aborts like a mismatch does.
verify_checksum() {
    local archive="$1" sums="$2" name expected actual
    name=$(basename "$archive")

    if [[ ! -s "$sums" ]] || ! command -v sha256sum >/dev/null 2>&1; then
        echo -e "${red}$(t checksum_unusable)${plain}"
        return 1
    fi

    # Matched by filename, and the leading * that sha256sum writes for a binary
    # entry is accepted. Comparing the hashes directly rather than piping into
    # `sha256sum -c` keeps this independent of the working directory, which the
    # paths in a SHA256SUMS file are relative to.
    expected=$(awk -v f="$name" '$2 == f || $2 == "*" f { print $1; exit }' "$sums")
    if [[ -z "$expected" ]]; then
        echo -e "${red}$(t checksum_unusable)${plain}"
        return 1
    fi

    actual=$(sha256sum "$archive" | awk '{ print $1 }')
    if [[ "$expected" != "$actual" ]]; then
        echo -e "${red}$(t checksum_fail)${plain}"
        return 1
    fi
    echo -e "${green}$(t checksum_ok)${plain}"
}

verify_release_manifest() {
    local tag="$1" sums="$2" base="$3" digest expected="" cpu verifier
    digest=$(sha256sum "$sums") || return 1
    case "$tag" in
        v1.2.5) expected=325eddeceef7acd117b876e9f68279c687dd01fda80943e9896ff79eea9afc11 ;;
        v1.0.0) expected=6281a032bf95783d76d81fd7f9c830ed4ae8bb8927a8f8420b786ab7d6043341 ;;
        v1.1.0) expected=483323f89db0e1b9885dab7a8b1dfa531376c66d94f0d34d6f306e8349e8ed9e ;;
        v1.2.0) expected=436e69bcf570990cb45eee33859c7bffeced7902334b6b91663588f26cf47239 ;;
    esac
    [[ "${digest%% *}" == "$expected" ]] && return 0
    fetch "$base/SHA256SUMS.sigstore.json" "$sums.sigstore.json" || return 1
    verifier=$(command -v cosign) || {
        case "$(arch)" in
            amd64) cpu=amd64; expected=318a99ade4156a0c4113aa983b46c0a0830fa7896a096c63121ee47b610a94c6 ;;
            arm64) cpu=arm64; expected=bbb2ebc765f483cf9fac42da8763dddc2b55b350ee12ea0c44a520a6d6d52334 ;;
            armv7) cpu=arm; expected=f64110015b4dc491a116f7887c12f0c09f8f91e64b9ec0820e3b423549dc64c4 ;;
            s390x) cpu=s390x; expected=0abe5b5410743ecfa84695b8f48c0e6b40717d0b377a993cd6d7a9d729a4b131 ;;
            *) echo "Install Cosign 3 for this architecture and run the installer again." >&2; return 1 ;;
        esac
        fetch "https://github.com/sigstore/cosign/releases/download/v3.1.6/cosign-linux-$cpu" "$workdir/cosign" || return 1
        printf '%s  %s\n' "$expected" "$workdir/cosign" | sha256sum -c - || return 1
        install -m 0755 "$workdir/cosign" /usr/local/bin/cosign || return 1
        verifier=/usr/local/bin/cosign
    }
    "$verifier" verify-blob --bundle "$sums.sigstore.json" \
        --certificate-identity "https://github.com/Sownix21/xS-UI/.github/workflows/release.yml@refs/tags/$tag" \
        --certificate-oidc-issuer "https://token.actions.githubusercontent.com" "$sums"
}

install_xS-UI() {
    # A private directory, not /tmp itself. The old path was predictable, so on
    # a shared host another user could pre-create the archive or the extracted
    # tree and have root install it.
    workdir=$(mktemp -d "${TMPDIR:-/tmp}/xS-UI-install.XXXXXXXX") || exit 1
    trap 'rm -rf "$workdir"' EXIT
    cd "$workdir" || exit 1

    local archive="$workdir/xS-UI-linux-$(arch).tar.gz"
    local sums="$workdir/SHA256SUMS"

    if [ $# == 0 ]; then
        last_version=$(curl -Ls "https://api.github.com/repos/Sownix21/xS-UI/releases/latest" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')
        if [[ ! -n "$last_version" ]]; then
            echo -e "${red}$(t fetch_fail)${plain}"
            exit 1
        fi
        printf "${green}$(t got_version)${plain}\n" "${last_version}"
    else
        last_version=$1
        printf "$(t begin_install)\n" "$1"
    fi

    # No --no-check-certificate. It was on every download here, which turns the
    # whole install into an unauthenticated fetch: anyone able to intercept it
    # chooses the binary that then runs as root.
    local base="https://github.com/Sownix21/xS-UI/releases/download/${last_version}"
    if ! fetch "${base}/xS-UI-linux-$(arch).tar.gz" "$archive"; then
        if [ $# == 0 ]; then
            echo -e "${red}$(t download_fail)${plain}"
        else
            printf "${red}$(t download_ver_fail)${plain}\n" "$1"
        fi
        exit 1
    fi
    if ! fetch "${base}/SHA256SUMS" "$sums"; then
        echo -e "${red}$(t sums_fetch_fail)${plain}"
        exit 1
    fi
    verify_release_manifest "$last_version" "$sums" "$base" || { echo "Release signature verification failed." >&2; exit 1; }
    verify_checksum "$archive" "$sums" || exit 1

    if [[ "$console_only" == true ]]; then
        tar -xzf "$archive" -C "$workdir" xS-UI/xS-UI.sh || return 1
        bash -n xS-UI/xS-UI.sh || return 1
        install -m 0755 xS-UI/xS-UI.sh /usr/bin/xS-UI
        return $?
    fi

    if ! tar zxf "$archive" -C "$workdir"; then
        echo -e "${red}$(t extract_fail)${plain}"
        df -h "$workdir" /usr/local 2>/dev/null
        exit 1
    fi
    rm -f "$archive"

    chmod +x xS-UI/xS-UI xS-UI/xS-UI.sh
    xS-UI/xS-UI -v >/dev/null || return 1

    # Retain absolute paths to certificates, bot state, databases and SQLite journals.
    local previous=/usr/local/xS-SUI
    if [[ -d "$previous" && ! -e /usr/local/xS-UI ]]; then
        ln -s "$previous" /usr/local/xS-UI || return 1
    fi
    if [[ -d "$previous" && /usr/local/xS-UI -ef "$previous" ]]; then
        if [[ "$init_system" == systemd ]]; then
            if systemctl is-active --quiet xS-SUI; then systemctl stop xS-SUI || return 1; fi
            if systemctl is-enabled --quiet xS-SUI; then systemctl disable xS-SUI || return 1; fi
            if [[ -d /etc/systemd/system/xS-SUI.service.d && ! -e /etc/systemd/system/xS-UI.service.d ]]; then
                ln -s /etc/systemd/system/xS-SUI.service.d /etc/systemd/system/xS-UI.service.d || return 1
            fi
        elif [[ "$init_system" == openrc && -x /etc/init.d/xS-SUI ]]; then
            if rc-service xS-SUI status >/dev/null 2>&1; then rc-service xS-SUI stop || return 1; fi
            rc-update del xS-SUI default 2>/dev/null || true
            if [[ -f /etc/conf.d/xS-SUI && ! -e /etc/conf.d/xS-UI ]]; then
                ln -s /etc/conf.d/xS-SUI /etc/conf.d/xS-UI || return 1
            fi
        fi
    fi
    if [[ -e /usr/local/xS-UI/ ]]; then
        if [[ "${init_system}" == "systemd" ]]; then
            if systemctl is-active --quiet xS-UI; then systemctl stop xS-UI || return 1; fi
        elif [[ "${init_system}" == "openrc" ]]; then
            if rc-service xS-UI status >/dev/null 2>&1; then rc-service xS-UI stop || return 1; fi
        fi
    fi

    cp xS-UI/xS-UI.sh /usr/bin/xS-UI
    mkdir -p /usr/local/xS-UI || return 1
    if ! cp -rf xS-UI/. /usr/local/xS-UI/; then
        echo -e "${red}$(t extract_fail)${plain}"
        df -h /usr/local 2>/dev/null
        rm -rf xS-UI
        exit 1
    fi
    if ! /usr/local/xS-UI/xS-UI -v >/dev/null 2>&1; then
        echo -e "${red}$(t broken_bin)${plain}"
        df -h /usr/local 2>/dev/null
        rm -rf xS-UI
        exit 1
    fi
    if [[ "${init_system}" == "systemd" ]]; then
        cp -f xS-UI/*.service /etc/systemd/system/
    fi
    rm -rf xS-UI

    config_after_install
    prepare_services

    if [[ "${init_system}" == "openrc" ]]; then
        install_openrc_service
        rc-update add xS-UI default
        rc-service xS-UI restart
    else
        systemctl enable xS-UI --now
    fi

    printf "${green}xS-UI v${last_version}${plain} $(t install_finished)\n"
    echo -e "$(t access_panel)${green}"
    /usr/local/xS-UI/xS-UI uri
    echo -e "${plain}"
    echo -e ""
    xS-UI help
}

echo -e "${green}$(t executing)${plain}"
console_only=false
if [[ "$1" == "--console-only" ]]; then
    console_only=true
    shift
else
    install_base
fi
install_xS-UI "$@"
