package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/danmt-3448/golib/internal/catalog"
	"github.com/danmt-3448/golib/internal/store"
)

type API struct {
	store store.Store // Store có ctx ở trên
	log   *slog.Logger
	keys  map[string]int // API key -> ID bạn đọc
}

// New dựng API với store, logger và bảng API key -> ID bạn đọc.
func New(s store.Store, log *slog.Logger, keys map[string]int) *API {
	return &API{store: s, log: log, keys: keys}
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /books", a.listBooks) // công khai, không cần key
	mux.HandleFunc("GET /books/{id}", a.getBook)
	mux.HandleFunc("POST /books", a.createBook)
	mux.Handle("POST /loans", a.requireKey(http.HandlerFunc(a.createLoan)))
	mux.HandleFunc("POST /events", a.createEvent) // phong bì sự kiện, không cần key
	mux.HandleFunc("GET /debug/panic", a.debugPanic) // route tạm để test recoverer

	// logging bọc ngoài, recoverer bọc trong: panic bị bắt rồi mới quay ra ghi log status=500
	return Chain(mux, a.logging, a.recoverer)
}

func (a *API) debugPanic(w http.ResponseWriter, r *http.Request) {
	panic("boom")
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) listBooks(w http.ResponseWriter, r *http.Request) {
	books, err := a.store.ListBooks(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, toJSON(books))
}

func (a *API) getBook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id phải là số dương")
		return // luôn return sau khi đã ghi lỗi
	}
	b, err := a.store.GetBook(r.Context(), id)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		writeError(w, http.StatusNotFound, "không tìm thấy sách")
	case err != nil:
		writeError(w, http.StatusInternalServerError,
			"internal error")
	default:
		writeJSON(w, http.StatusOK, oneJSON(b))
	}
}

func (a *API) createBook(w http.ResponseWriter, r *http.Request) {
	var in createBookReq
	if err := decodeJSON(w, r, &in); err != nil {
		writeAPIError(w, err) // 415 / 400 / 413 tuỳ loại lỗi decode
		return
	}
	if errs := in.validate(); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, errorBody{
			Error: "dữ liệu không hợp lệ", Fields: errs}) // 422 + field sai
		return
	}
	b, err := a.store.AddBook(r.Context(), catalog.Book{
		ISBN:      in.ISBN,
		Title:     in.Title,
		Author:    in.Author,
		Year:      in.Year,
		Genre:     in.Genre,
		Copies:    in.Copies,
		Available: in.Copies, // sách mới: còn nguyên trên kệ
	})
	switch {
	case errors.Is(err, catalog.ErrDuplicateISBN):
		writeError(w, http.StatusConflict, "ISBN đã tồn tại")
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		// Location phải đặt TRƯỚC WriteHeader (writeJSON gọi WriteHeader)
		w.Header().Set("Location", "/books/"+strconv.Itoa(b.ID))
		writeJSON(w, http.StatusCreated, oneJSON(b))
	}
}

func (a *API) createLoan(w http.ResponseWriter, r *http.Request) {
	memberID, ok := MemberID(r.Context()) // ID do requireKey gắn vào context
	if !ok {
		writeError(w, http.StatusUnauthorized, "missing member")
		return
	}
	var in struct {
		BookID int `json:"book_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "JSON không hợp lệ")
		return
	}
	loan, err := a.store.Borrow(r.Context(), in.BookID, memberID)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		writeError(w, http.StatusNotFound, "không tìm thấy sách")
	case errors.Is(err, catalog.ErrNoCopies),
		errors.Is(err, catalog.ErrLimitReached):
		writeError(w, http.StatusConflict, err.Error())
	case err != nil:
		writeError(w, http.StatusInternalServerError, "internal error")
	default:
		writeJSON(w, http.StatusCreated, LoanJSON{
			BookID:     loan.BookID,
			MemberID:   loan.MemberID,
			BorrowedAt: loan.BorrowedAt,
			DueAt:      Date(loan.DueAt), // = ngày mượn + 14 ngày
			ReturnedAt: loan.ReturnedAt,
		})
	}
}
