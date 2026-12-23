package main

// groups: nhóm của từng ca, theo thứ tự hiển thị — giữ khớp bảng *Danh sách ca* trong README.md.
// Thêm ca mới → thêm ID vào đúng nhóm.
var groups = []struct {
	name, spec string
	ids        []string
}{
	{"Tài khoản", "0001", []string{"R01", "R02", "R03", "R04"}},
	{"Ứng dụng mở rộng", "0003", []string{"R05"}},
	{"Ví", "0007", []string{"R06", "R07", "R08"}},
	{"Giftcode", "0008, 0011", []string{"R09", "R10", "R11", "R12", "R13", "R14"}},
	{"Caro", "0004–0006, 0009–0011", []string{"R15", "R16", "R17", "R18", "R19", "R20", "R21", "R22"}},
	{"Bảo mật", "architecture", []string{"R23", "R24", "R25"}},
}

func groupOf(id string) string {
	for _, g := range groups {
		for _, x := range g.ids {
			if x == id {
				return g.name
			}
		}
	}
	return "?"
}

// titles: tên ca hiển thị trong báo cáo — giữ khớp cột *Kiểm gì* trong README.md (bản ngắn).
var titles = map[string]string{
	"R01": "Đăng ký, đăng nhập, cookie phiên",
	"R02": "Sai thông tin đăng nhập",
	"R03": "Đăng xuất chỉ hủy phiên hiện tại",
	"R04": "WebSocket đóng khi phiên đăng xuất",
	"R05": "Danh sách ứng dụng có Caro",
	"R06": "Ví tài khoản mới, chưa đăng nhập",
	"R07": "Không xem giao dịch của người khác",
	"R08": "Sổ ví cuối lượt",
	"R09": "Nhập giftcode",
	"R10": "Nhập lại giftcode",
	"R11": "Nhập đồng thời",
	"R12": "Code không có / tắt / hết hạn / hết lượt",
	"R13": "Quà nhiều phần (PXC + vé)",
	"R14": "Handler lỗi tạm, quản trị gọi lại",
	"R15": "Chơi với máy",
	"R16": "Ghép phòng Đấu, mức cược",
	"R17": "Phòng tự tạo, vào bằng mã",
	"R18": "Trận có cược: giữ / chia tiền",
	"R19": "Đầu hàng, thoát trận",
	"R20": "Kết nối lại giữa trận",
	"R21": "Lịch sử, chi tiết, thống kê",
	"R22": "Điểm xếp hạng và vé",
	"R23": "Health, API nội bộ không ra ngoài",
	"R24": "Admin key sai / của service khác",
	"R25": "CORS",
}
