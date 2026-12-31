# xS-UI 1.3.8 · Hướng dẫn quản trị và sử dụng

[Thay đổi và hướng dẫn nâng cấp](../1.3.8.md) · Mở menu tùy chọn để hiện các trường bổ sung. Nút lưu cài đặt chung của DNS và định tuyến nằm dưới mỗi biểu mẫu. Khi khôi phục bản sao lưu, hệ thống sẽ xóa cấu hình ngụy trang Hysteria2 dùng để chia sẻ tệp cục bộ. Hãy kiểm tra thư mục trước khi bật lại.

**Định tuyến trong phiên bản 1.3.4.** Sao lưu cơ sở dữ liệu trước khi nâng cấp. Quy tắc định tuyến, quy tắc DNS và máy chủ DNS được lưu riêng từng mục. Thứ tự mới có hiệu lực ngay. Dùng nút Lưu của trang cho cài đặt chung và bộ quy tắc. Các thay đổi tương thích được áp dụng mà không cần khởi động lại lõi. Khi dùng API, hãy truy cập `rules`, `dnsrules` và `dnsservers` riêng với `config`.

[English](../en/README.md) · [فارسی](../fa/README.md) · [Русский](../ru/README.md) · [Tiếng Việt](../vi/README.md) · [简体中文](../zh-Hans/README.md) · [繁體中文](../zh-Hant/README.md)

Di chuột hoặc dùng bàn phím để xem gợi ý. Nhấn **?** hoặc **F1**, rồi chạm vào điều khiển để đọc hướng dẫn mà không chạy thao tác. Chọn **Thoát trợ giúp** hoặc nhấn **Escape** trước khi chỉnh sửa. Các biểu tượng trợ giúp riêng của biểu mẫu vẫn hoạt động.

Có thể quảng bá nút thoát Tailscale riêng với các tuyến mạng con. Bật bộ nhớ đệm DNS trước khi dùng chế độ đệm lạc quan. Quản lý máy chủ DNS và quy tắc định tuyến trong các thẻ tương ứng. Nhật ký khởi động liệt kê các danh sách nhúng bị bỏ qua.

**Khách hàng → chỉ báo IP.** Di chuột, dùng phím Tab hoặc chạm vào chấm để xem IP đang hoạt động và tối đa 16 IP riêng biệt bị từ chối do vượt giới hạn trong 5 phút qua. Danh sách cập nhật mỗi 5 giây khi mở. Các địa chỉ IPv6 cùng mạng /64 dùng chung một vị trí. Lịch sử trong bộ nhớ sẽ mất khi khởi động lại lõi.

## Cập nhật và bảo vệ tài khoản

1. Mở Tổng quan → Sao lưu và khôi phục, tải cơ sở dữ liệu và sao chép riêng khóa cùng chứng chỉ TLS. Giữ quyền vào dòng lệnh máy chủ. Làm theo [hướng dẫn cài đặt](../../README.md#install-or-upgrade). Đặt `XSUI_LANG=vi` để chạy trình cài đặt tiếng Việt. Đăng nhập lại và kiểm tra phiên bản trong thông tin hệ thống.
2. Đổi mật khẩu mặc định. Trong phần bảo mật quản trị viên, kết nối ứng dụng tạo mã, xác nhận mật khẩu và mã hiện tại. Cất mã khôi phục dùng một lần ở nơi ngoại tuyến. Thu hồi phiên lạ và đồng bộ giờ máy chủ. Token API v2 có vòng đời riêng.
3. Thiết lập riêng địa chỉ bảng điều khiển và dịch vụ đăng ký. Địa chỉ lắng nghe phải có trên giao diện mạng cục bộ. Để trống khi cần nghe trên mọi giao diện. Sau NAT, nhập tên miền công khai vào trường tên miền, cài đúng cặp chứng chỉ và khóa. Nếu dùng proxy ngược, nhập URL HTTPS đầy đủ gồm cổng và đường dẫn đăng ký. Chuyển tiếp tham số và tiêu đề thiết bị. Xác nhận địa chỉ mới của bảng điều khiển trước hạn tự khôi phục.
4. Tạo mẫu TLS, thêm đầu vào tương thích rồi gán cho tài khoản thử. Kiểm tra địa chỉ phía máy khách vì cấu hình tùy chỉnh có thể ghi đè tên miền mới. Thử kết nối và kiểm tra lưu lượng.

## Phân phối liên kết

Mở Khách hàng → QR. Hãy phân biệt các liên kết sau.

- URL đăng ký tải cấu hình. Khách mới có token ngẫu nhiên. Chuyển từng tài khoản cũ, thử đường dẫn mới trên mọi thiết bị rồi tắt đường dẫn cũ. Thay token sẽ vô hiệu hóa URL trước đó. Nếu bị lộ hãy đổi cả thông tin kết nối đã tải về.
- Trung tâm ứng dụng dùng cùng URL với `?format=page`. Trang này hiển thị trạng thái, dung lượng, hạn dùng và cách nhập. Không cho phép dùng ví hay xóa thiết bị. URL cũ không tiết lộ token mới.
- Bảng riêng tại `/p/` dùng khóa khác. Chỉ gửi cho chủ tài khoản vì có thể dùng ví, xem đơn, gia hạn và quản lý thiết bị. Chọn giao diện trong Cài đặt → Bot và bảng đăng ký.

Trong Cài đặt → Trung tâm ứng dụng, lưu riêng nhận diện trình duyệt và tiêu đề `Profile-Web-Page-Url`. Trình duyệt yêu cầu HTML sẽ thấy trang giới hạn. Ứng dụng nhận cấu hình theo tên sản phẩm. Tham số định dạng chỉ định rõ luôn ưu tiên. Khi tắt nhận diện và tiêu đề vẫn có thể mở trang giới hạn trực tiếp.

| format | Nội dung | Bit tắt |
| --- | --- | --- |
| links | Liên kết thường theo cài đặt mã hóa · v2rayNG, Streisand | 1 |
| json | JSON sing-box · Hiddify, HiddifyNext | 2 |
| clash | YAML Mihomo | 4 |
| happ | Chuẩn hóa SOCKS và bỏ proxy HTTP | 16 |
| ghostlane | Liên kết thường cho GhostLane | 32 |

Ứng dụng chưa nhận diện nhận liên kết thường. Thêm `?format=links` nếu Hiddify cũ cần dạng này. Chặn toàn cục luôn ưu tiên. Vào sửa khách để giới hạn thêm. Khi sửa hàng loạt trong mục giới hạn kết nối, chỉ đánh dấu thay định dạng nếu muốn thay toàn bộ lựa chọn cho nhóm. API v2 dùng tổng các bit trong `disabledFormats`. Ví dụ `setLimits` với `{"ids":[12,17],"disabledFormats":20}` chặn Clash và Happ. Số 0 kế thừa thiết lập chung. Bỏ qua trường này khi sửa sẽ giữ nguyên giá trị. Quy tắc áp dụng cho GET và HEAD.

## Thiết lập ứng dụng

Bot và trang thuê bao hiển thị danh sách ứng dụng tương thích cùng một liên kết để sao chép cho mỗi định dạng. Dùng địa chỉ đăng ký gốc cho v2rayNG và Streisand. Hiddify và sing-box dùng chung JSON. Mỗi ứng dụng vẫn có thể có mã QR và nút mở riêng. Bộ lọc giao thức tạo liên kết riêng.

**Khi nâng cấp**, thay `?format=hiddify` bằng `?format=json`, giữ nguyên mã truy cập và bộ lọc `&app=…` nếu có. Địa chỉ gốc tự nhận diện Hiddify. Bit 8 đã ngừng sử dụng. Bit 2 chặn JSON với mọi ứng dụng. Ẩn ứng dụng chỉ loại bỏ lối tắt.

Mở từng hàng và chọn riêng Sao chép, QR hoặc Mở ứng dụng. Ứng dụng đề xuất lên đầu. Số nhỏ đứng trước trong nhóm. Nhập URL HTTPS chính thức cho Android, iOS, Windows, macOS, Linux. Nếu có URL thì chỉ hiện cho hệ điều hành đã khai báo. Để trống tất cả để hiện mọi nơi. Ghi phiên bản tối thiểu và hướng dẫn cài đặt. Chỉ đánh dấu hỗ trợ ID sau khi kiểm tra lần cập nhật trong danh sách thiết bị.

Để trống giao thức để dùng đầu ra mặc định. Khi nhập danh sách, cần có đầu vào tương thích đang bật và liên kết ứng dụng sẽ lọc cấu hình. Trong Khách hàng → QR → Xem trước, kiểm tra lý do bỏ qua đầu vào. Không tải đăng ký bên ngoài khi xem trước. Clash bỏ qua loại không hỗ trợ và Realm. Ẩn ứng dụng vẫn cho phép cấu hình chung. Tắt tài khoản nếu cần ngừng dịch vụ.

Happ, sing-box và GhostLane mặc định chỉ có QR. Thử trên phiên bản đích trước khi bật mở trực tiếp cho Hiddify, v2rayNG, Streisand hoặc Clash. Người dùng mở trung tâm từ trình duyệt, bảng riêng, menu liên kết của bot hoặc tài khoản đã liên kết trong Mini App. Chọn hệ điều hành, cài ứng dụng và mở hồ sơ, dán URL vào Thêm đăng ký hoặc quét QR từ màn hình khác. Làm mới, chọn máy chủ rồi kết nối. Nếu trống hãy kiểm tra hạn, định dạng, đầu vào và thiết bị.

### Tài khoản hết hạn

Mở **Khách hàng → Công cụ → Tài khoản hết hạn**. Tự lưu trữ mặc định tắt. Chọn 1–3650 ngày từ lúc hết hạn (mặc định 30), loại trừ khách hàng hoặc nhóm, xem trước rồi lưu. Tài khoản quá hạn chưa liên kết Telegram có thể được lưu trữ ngay ở lần kiểm tra hàng giờ tiếp theo.

Với 30 ngày, sau 15 ngày mỗi người dùng Telegram liên kết nhận cảnh báo bằng ngôn ngữ đã chọn và nút gia hạn, độc lập với lời nhắc tùy chọn. Nếu gửi trễ, khách vẫn có đủ 15 ngày kể từ khi Telegram chấp nhận tin. Lỗi gửi sẽ chặn lưu trữ. Gia hạn sẽ hủy thời hạn cũ.

Chỉ áp dụng cho tài khoản hết hạn bị hệ thống tắt. Bỏ qua tài khoản chờ dùng lần đầu, không giới hạn thời gian hoặc dung lượng, tắt thủ công, còn thanh toán hay hoàn tiền đang xử lý, tự gia hạn hoặc còn số dư. Kho lưu trữ ẩn tài khoản và chặn truy cập, giữ lịch sử thanh toán và kiểm toán. Khôi phục giữ trạng thái tắt và miễn lần hết hạn này. Để xóa vĩnh viễn, khôi phục rồi xóa riêng.

### SSH và MTProxy

Trong **Đầu vào → Thêm**, chọn cổng TCP còn trống, đặt địa chỉ công khai mà người dùng truy cập được và gán khách hàng. Quản lý thông tin đăng nhập tại **Khách hàng → Sửa → Cấu hình**. Mỗi kết nối tuân theo định tuyến, thống kê lưu lượng và giới hạn của khách hàng.

**SSH** chỉ hỗ trợ chuyển tiếp TCP. Shell, chạy lệnh, truyền tệp và chuyển tiếp cổng ngược đều bị tắt. Để trống khóa máy chủ để tạo khóa Ed25519 khi thêm mới hoặc giữ khóa hiện có khi sửa. Bạn có thể nhập khóa riêng dành cho máy chủ, không mã hóa. Mở lại đầu vào để kiểm tra dấu vân tay và cập nhật cấu hình khách sau khi đổi khóa. Cho phép 1–10 lần xác thực mỗi kết nối, mặc định 3. Dùng mật khẩu, một khóa công khai OpenSSH hoặc cả hai. Để chỉ dùng khóa, xóa mật khẩu và cấu hình khóa riêng trên thiết bị. Xuất tự động JSON sing-box và YAML Mihomo cần mật khẩu và kèm khóa công khai của máy chủ.

**MTProxy** dành cho Telegram. Nhập tên miền vào trường TLS, bỏ giao thức và đường dẫn. Telegram kết nối tới địa chỉ công khai. Đồng hồ hai bên không được lệch quá hai phút. Thời gian chờ khi nhàn rỗi là 30–86400 giây, mặc định 300. Đường ra cần truy cập Telegram qua IPv4. Tùy chọn cập nhật hàng giờ lấy địa chỉ CDN từ `core.telegram.org`. Các trung tâm dữ liệu chính dùng địa chỉ tích hợp.

Mỗi khách hàng có liên kết Telegram riêng cho từng đầu vào. Đổi mã bí mật MTProxy sẽ vô hiệu hóa mọi liên kết Telegram trước đó của khách hàng này. Liên kết nằm riêng ngoài gói VPN, trong trang cá nhân, bot và hộp thoại QR của khách hàng. Bật liên kết thường và cho phép sao chép để mở trực tiếp hoặc QR để quét. Giới hạn thiết bị nghiêm ngặt lớn hơn 0 sẽ ẩn liên kết vì Telegram không gửi mã thiết bị.

### Giao thức truyền tải XHTTP

1. Trong kết nối vào hoặc ra, chọn VLESS, VMess hoặc Trojan rồi bật XHTTP. Đặt cùng Host và Path ở hai đầu, dùng chứng chỉ TLS hợp lệ và để trống Flow VLESS. Thử `auto` trước. `packet-up` gửi từng yêu cầu, `stream-up` dùng hai luồng, `stream-one` dùng một yêu cầu hai chiều. Proxy ngược phải chuyển đủ đường dẫn và tham số, không giữ bộ đệm. Với HTTP/3 chỉ đặt `h3` trong ALPN và mở cổng UDP.
2. Giữ mặc định khi thử. Chỉ tin cậy CIDR của proxy do bạn quản lý và có lọc tiêu đề. Mặc định dùng IP kết nối. Với proxy tin cậy, hệ thống đọc `X-Forwarded-For` từ phải đến địa chỉ đầu tiên không tin cậy. Kiểm tra chỉ báo IP trước khi bật giới hạn.
3. Dùng liên kết thường cho ứng dụng hỗ trợ XHTTP. VLESS cũng xuất được cho phiên bản Mihomo tương thích. JSON sing-box chuẩn bỏ qua XHTTP. Nếu không còn nút phù hợp, cập nhật sẽ báo lỗi. Hãy cấp thêm kết nối tương thích.

Khi thay thế đầu vào, kết nối còn hoạt động có thể tiếp tục nếu thông tin đăng nhập không đổi. Đổi thông tin hoặc xóa người dùng sẽ thu hồi quyền cũ ngay cả khi dùng lại tên. IP vẫn được tính khi một chiều TCP còn mở.

## Giới hạn và Pulse

**Kích hoạt khi dùng lần đầu** bắt đầu tính thời hạn khi phát sinh lưu lượng đầu tiên.

Giới hạn IP đếm địa chỉ đồng thời, nhiều thiết bị có thể dùng chung một IP. Chấm đỏ báo lần từ chối gần đây. Giới hạn kết nối đếm phiên. Giới hạn tốc độ Mbps tính tổng theo khách, tách chiều tải lên và xuống. Số 0 là không giới hạn. Trong thống kê chuyển giữa lưu lượng và tốc độ trực tiếp. Chọn bắt đầu khi dùng lần đầu hoặc đặt lại định kỳ theo gói. Mỗi IPv4 chiếm một chỗ. Các địa chỉ IPv6 cùng mạng `/64` dùng chung một chỗ. Đóng kết nối cuối cùng sẽ giải phóng chỗ ngay. Khi hết chỗ, mạng mới có thể thay nhóm không có lưu lượng trong mười phút. IPv4 và IPv6 được tính riêng.

Khi có giới hạn thiết bị, mỗi lần tải đăng ký sẽ ghi giá trị băm của `X-HWID`. Chế độ tương thích chấp nhận thiếu ID. Chế độ nghiêm ngặt từ chối. Xem lần tải gần nhất và xóa thiết bị cũ để giải phóng chỗ. Giảm giới hạn vẫn giữ thiết bị cũ. Xóa chỗ không thu hồi cấu hình đã lưu.

Pulse so sánh phiên và chỗ giữ mỗi 30 giây. Phiên yên lặng vẫn có thể hoạt động. Trong mạng và bản đồ, cài DB-IP Lite cho ASN và thành phố. Chọn lưu 1–90 ngày và tùy chọn tải hằng tháng. So sánh nhà mạng theo đầu vào, giao thức và số lần ngắt sớm. Mẫu nhỏ hoặc máy chủ trung gian có thể làm lệch kết quả. Vị trí chỉ gần đúng.

### Thứ tự, tương thích và tên nút đăng ký

1. Cài cơ sở ASN trong **Pulse → Mạng và bản đồ** và chờ thu thập dữ liệu. Trong **Cài đặt → Đăng ký**, bật xếp theo chất lượng ISP và lưu. Mỗi lần cập nhật, IP yêu cầu xác định ISP. Với proxy ngược, chỉ khai báo proxy tin cậy và khởi động lại bảng điều khiển. Tải qua VPN có thể nhận diện mạng của lối ra.
2. Mặc định tắt. Trong sáu giờ gần nhất, mỗi đầu vào cần 20 phiên đã đóng thuộc ít nhất hai khoảng năm phút hoàn chỉnh và hoạt động trong giờ qua. Chênh lệch từ 10 điểm sẽ nâng thứ hạng. Liên kết ngoài và nút thiếu mẫu giữ nguyên vị trí. Khi có sự cố, thiếu dữ liệu hoặc Pulse bận, thứ tự gốc được giữ. Ứng dụng vẫn chọn máy chủ.
3. URL JSON không đổi. Ứng dụng sing-box chính thức từ 1.15 dùng tên phương thức phân mảnh TLS. Bản cũ dùng trường logic. Trước 1.14, đường tải đơn giản được chuyển đổi và nút không tương thích như Realm hoặc Gecko bị bỏ qua. Nếu không còn nút hoặc không giữ được tùy chọn HTTP bắt buộc, cập nhật ứng dụng. Hiddify và bản không xác định dùng JSON tiêu chuẩn. Kiểm tra mẫu tùy chỉnh riêng.
4. Trong **Tên nút đăng ký**, chọn khách và đầu vào để xem trước. Ví dụ `{USERNAME} · {INBOUND} · {PROTOCOL}`. Ưu tiên đầu vào, nhóm rồi mặc định. Để trống để khôi phục tên gốc. Lưu và làm mới đăng ký. `{GROUP}` và `{REMARK}` có thể lộ nhãn nội bộ. `{INDEX}` bắt đầu từ 1, `{REMAINING}` dùng GiB và `{EXPIRY}` dùng ngày UTC. Đổi tên có thể làm mất lựa chọn đã lưu.
5. Trong **Pulse → Mạng và bản đồ → Chẩn đoán**, chọn thời gian, lọc ISP và nhóm theo đầu vào hoặc giao thức. Điểm cần 20 phiên đóng, gồm phản hồi 60% và tránh ngắt trước 10 giây khi chưa tải xuống 40%. Linux hiển thị RTT và truyền lại trên socket TCP đo được. TLS trực tiếp đo VLESS, VMess, Trojan, AnyTLS và HTTP. Từ chối đăng nhập rõ ràng được đếm trên các giao thức này trừ VMess. Gạch ngang là chưa ghi nhận. Dấu hiệu chỉ để tham khảo. Lịch sử lưu riêng ngoài bản sao lưu.

## Quy tắc địa lý

**DNS → Thêm máy chủ DNS.** Tìm mẫu, chọn kiểu kết nối, kiểm tra thẻ rồi lưu. Mặc định là HTTPS. Đổi nhà cung cấp hoặc kiểu kết nối sẽ điền lại các trường. Xóa lựa chọn để chỉnh thủ công. Các bộ lọc HaGeZi chạy qua Control D. Chọn thẻ đã lưu trong quy tắc DNS hoặc làm máy chủ mặc định. Mẫu HTTPS kết nối thẳng tới IP để tránh phải tra cứu DNS trước. Tên máy chủ TLS được dùng để kiểm tra chứng chỉ và gửi yêu cầu HTTPS.

Trong **Quy tắc** hoặc **DNS**, tắt một quy tắc để bỏ qua mà vẫn giữ vị trí của nó. Bạn vẫn không thể xóa kết nối đầu ra hay máy chủ DNS mà quy tắc tham chiếu. Kéo tay nắm hoặc dùng mũi tên để đổi thứ tự ưu tiên. Mỗi thay đổi được lưu ngay. Hệ thống kiểm tra quy tắc trước khi bật lại. Các quy tắc cũ vẫn bật sau khi nâng cấp. API nhận `enable: false` hoặc `enable: true`. Nếu bỏ qua `enable`, trạng thái cũ được giữ khi sửa và quy tắc mới mặc định bật.

Để nhập nhiều bộ quy tắc, dán mỗi URL HTTP hoặc HTTPS trên một dòng hoặc tải tệp văn bản lên. Bảng điều khiển nhận diện tệp nhị phân `.srs` và tệp nguồn `.json` theo tên tệp. Các URL khác dùng định dạng mặc định. Kiểm tra bản xem trước trước khi lưu. Với các thẻ trùng nhau, hệ thống nhập mục mới đầu tiên. Xóa mục đó để chọn mục kế tiếp.

Trong Quy tắc thêm bộ từ danh mục, tham chiếu thẻ trong định tuyến hoặc DNS rồi lưu. Mở bộ quy tắc địa lý, tải lại và kiểm tra số tham chiếu. Cập nhật ngay để tải và kiểm tra tệp nhị phân. Sau lần thành công đầu tiên khởi động lại lõi một lần để đọc tệp cục bộ. Lõi theo dõi các lần thay tệp tiếp theo. Lưu riêng lịch 1–720 giờ. Theo dõi kích thước, thời gian và lỗi. Nguồn tùy chỉnh giữ nguyên. Cùng URL dùng chung bộ nhớ đệm. Tải lỗi giữ tệp tốt. Khôi phục phiên bản trước sẽ dừng tự cập nhật. Tải lại khi chuyển máy chủ.

## Telegram và bán hàng

Tạo bot qua BotFather, bắt đầu trò chuyện riêng. Trong cài đặt bot lưu token và ID quản trị dạng số rồi bật bot. Cài thủ công cần Python 3.10+ và venv. Lưu công tắc chung và các nhóm đăng nhập, bảo mật, Pulse, IP, thiết bị, biên lai, thanh toán, lỗi, cổng, gia hạn, hạn mức, sao lưu, hệ thống và quy tắc. Gửi thử. Xác nhận cho khách và phê duyệt thủ công cần thiết vẫn hoạt động.

Trong Cài đặt → xS-Pay, đặt giá toman, số ngày, lưu lượng, đầu vào và giới hạn. Gói mới cấp tài khoản, gia hạn đặt lại mức dùng và bổ sung giữ nguyên mức dùng. Hóa đơn lưu điều kiện lúc mua. Chỉ bật phương thức đã có thông tin người bán và tỷ giá phù hợp. Thử mua và cấp dịch vụ. Kiểm tra khoản tiền và mã tham chiếu duy nhất tại ngân hàng. So ảnh biên lai và khớp SMS qua Relay chỉ hỗ trợ xét duyệt. Kiểm tra hóa đơn trước khi cấp lại. Ghi lý do hoàn tiền và kiểm tra riêng khoản chuyển ngoài cùng quyền truy cập đã cấp.

Trong **Cài đặt → xS-Pay → Bán công khai**, bật riêng từng kênh web, Mini App hoặc bot Telegram. Cấu hình gói chuyển khoản, giá và cách tạo tài khoản của bot tại đây. Duyệt biên lai trong Telegram. Nhập địa chỉ HTTPS của đăng ký cho web và Mini App. Nếu đường dẫn là `/sub/`, cửa hàng ở `/sub/store/`, Mini App ở `/sub/store/mini`. Bật Stars, liên kết người dùng Telegram rồi mở `/pay`. Chọn tài khoản để xem gói và trung tâm ứng dụng. Sau mười phút hãy mở lại nếu xác thực hết hạn. URL ngắn cho BotFather là `https://example.org/m/` trên máy chủ đăng ký. Chuyển cả `/m/` và `/m/stars` qua proxy ngược. Dùng URL đầy đủ nếu chỉ chuyển đường dẫn đăng ký. Kartik tạo liên kết `/p/` riêng cho từng hóa đơn. Nhập khóa bí mật của trang web vào xS-Pay và chỉ gửi liên kết thanh toán tương ứng cho khách.

Trong ưu đãi, cho phép bán qua Telegram và trang thuê bao, rồi thêm Kartik vào các phương thức thanh toán được phép. Chọn Kartik trong bot để mở cổng thanh toán. Khi chuyển khoản thủ công, bot yêu cầu bằng chứng. Lịch sử hóa đơn trên trang riêng mặc định được thu gọn. **Khách hàng → Sửa → Telegram · xS-Pay → Xóa lịch sử trang thuê bao** chỉ ẩn hóa đơn cũ đối với thuê bao đó. Đơn đang xử lý, số dư ví, hóa đơn mới và hồ sơ quản trị vẫn được giữ lại.

## Giao diện và phục hồi

**Đặt lại trên VPS.** `xS-UI setting -reset` khôi phục mặc định cho bảng điều khiển và đăng ký, gồm cổng, đường dẫn, tên miền và đường dẫn chứng chỉ. Thay đổi truy cập đang chờ xác nhận sẽ bị hủy. Cấu hình lõi, máy chủ DNS, quy tắc DNS và định tuyến được giữ nguyên. Với dữ liệu đã mất do phiên bản cũ, hãy dùng bản sao lưu trước lần đặt lại.

Chọn Classic hoặc Liquid Glass trong bảng màu. Di chuột hoặc chạm vào dấu hỏi để xem hướng dẫn. Chạm mã QR của khách để sao chép URL, trừ mã chỉ cho phép quét. Bản SQLite chứa bí mật, định dạng, thông báo và lịch quy tắc. Xem trước khi khôi phục, kiểm tra quyền quản trị cùng đường dẫn chứng chỉ. Sao lưu riêng TLS, dữ liệu bot và lịch sử Pulse. Bản định kỳ thông thường không mã hóa. Giữ riêng khóa cho kho mã hóa tùy chọn.
