package store

// Kiểm tra lúc biên dịch: *MemberStore phải luôn thoả Store.
var _ Store = (*MemberStore)(nil)
