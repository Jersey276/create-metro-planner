package window

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// GTK n'accepte d'appels que depuis le fil qui l'a initialisé : la goroutine
// principale y est attachée dès le chargement, et Run doit être appelé d'elle.
func init() { runtime.LockOSThread() }

const scheme = "app"

var (
	gtkInitCheck        func(argc, argv uintptr) bool
	gtkWindowNew        func(kind int32) uintptr
	gtkWindowSetTitle   func(w uintptr, title string)
	gtkWindowSetSize    func(w uintptr, width, height int32)
	gtkContainerAdd     func(c, child uintptr)
	gtkWidgetShowAll    func(w uintptr)
	gtkMain             func()
	gtkMainQuit         func()
	gSignalConnectData  func(inst uintptr, signal string, cb, data, destroy uintptr, flags int32) uint64
	gObjectRef          func(o uintptr) uintptr
	gObjectUnref        func(o uintptr)
	gIdleAdd            func(cb, data uintptr) uint32
	gMemdup2            func(p unsafe.Pointer, n uint64) uintptr
	gFree               uintptr
	gMemStreamNew       func(data uintptr, n int64, destroy uintptr) uintptr
	gInputStreamReadAll func(s uintptr, buf unsafe.Pointer, n uint64, read *uint64, cancel, err uintptr) bool

	wkContextDefault  func() uintptr
	wkRegisterScheme  func(ctx uintptr, scheme string, cb, data, destroy uintptr)
	wkSecurityManager func(ctx uintptr) uintptr
	wkSchemeCORS      func(sm uintptr, scheme string)
	wkSchemeSecure    func(sm uintptr, scheme string)
	wkViewNewWithCtx  func(ctx uintptr) uintptr
	wkViewLoadURI     func(v uintptr, uri string)
	wkReqURI          func(r uintptr) string
	wkReqMethod       func(r uintptr) string
	wkReqBody         func(r uintptr) uintptr
	wkRespNew         func(stream uintptr, n int64) uintptr
	wkRespSetStatus   func(resp uintptr, code uint32, reason uintptr)
	wkRespSetType     func(resp uintptr, ctype string)
	wkReqFinish       func(r, resp uintptr)
)

var (
	bindOnce sync.Once
	bindErr  error
)

// bind loads GTK and WebKit once.
func bind() error {
	bindOnce.Do(func() {
		bindErr = load([]string{gtkLib, gobjectLib, glibLib, gioLib, webkitLib}, symbols)
	})
	return bindErr
}

// symbol is a C function to bind. A *uintptr fn keeps the bare address, for a
// function handed to C rather than called from Go (g_free).
type symbol struct {
	fn        any
	lib, name string
}

// load opens the libraries and binds the symbols. A missing library means
// WebKit is not installed; a missing function, that it is too old.
//
// Chaque symbole est cherché avant d'être lié : RegisterLibFunc panique sur un
// symbole absent, et une distribution ancienne afficherait une pile Go au lieu
// du message.
func load(names []string, syms []symbol) error {
	libs := map[string]uintptr{}
	for _, name := range names {
		h, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			return ErrWebKitMissing
		}
		libs[name] = h
	}
	for _, s := range syms {
		addr, err := purego.Dlsym(libs[s.lib], s.name)
		if err != nil {
			return fmt.Errorf("%w (%s absent de %s)", ErrWebKitTooOld, s.name, s.lib)
		}
		if p, ok := s.fn.(*uintptr); ok {
			*p = addr
			continue
		}
		purego.RegisterFunc(s.fn, addr)
	}
	return nil
}

const (
	gtkLib     = "libgtk-3.so.0"
	gobjectLib = "libgobject-2.0.so.0"
	glibLib    = "libglib-2.0.so.0"
	gioLib     = "libgio-2.0.so.0"
	webkitLib  = "libwebkit2gtk-4.1.so.0"
)

var symbols = []symbol{
	{&gtkInitCheck, gtkLib, "gtk_init_check"},
	{&gtkWindowNew, gtkLib, "gtk_window_new"},
	{&gtkWindowSetTitle, gtkLib, "gtk_window_set_title"},
	{&gtkWindowSetSize, gtkLib, "gtk_window_set_default_size"},
	{&gtkContainerAdd, gtkLib, "gtk_container_add"},
	{&gtkWidgetShowAll, gtkLib, "gtk_widget_show_all"},
	{&gtkMain, gtkLib, "gtk_main"},
	{&gtkMainQuit, gtkLib, "gtk_main_quit"},
	{&gSignalConnectData, gobjectLib, "g_signal_connect_data"},
	{&gObjectRef, gobjectLib, "g_object_ref"},
	{&gObjectUnref, gobjectLib, "g_object_unref"},
	{&gIdleAdd, glibLib, "g_idle_add"},
	{&gMemdup2, glibLib, "g_memdup2"},
	{&gFree, glibLib, "g_free"},
	{&gMemStreamNew, gioLib, "g_memory_input_stream_new_from_data"},
	{&gInputStreamReadAll, gioLib, "g_input_stream_read_all"},
	{&wkContextDefault, webkitLib, "webkit_web_context_get_default"},
	{&wkRegisterScheme, webkitLib, "webkit_web_context_register_uri_scheme"},
	{&wkSecurityManager, webkitLib, "webkit_web_context_get_security_manager"},
	{&wkSchemeCORS, webkitLib, "webkit_security_manager_register_uri_scheme_as_cors_enabled"},
	{&wkSchemeSecure, webkitLib, "webkit_security_manager_register_uri_scheme_as_secure"},
	{&wkViewNewWithCtx, webkitLib, "webkit_web_view_new_with_context"},
	{&wkViewLoadURI, webkitLib, "webkit_web_view_load_uri"},
	{&wkReqURI, webkitLib, "webkit_uri_scheme_request_get_uri"},
	{&wkReqMethod, webkitLib, "webkit_uri_scheme_request_get_http_method"},
	{&wkReqBody, webkitLib, "webkit_uri_scheme_request_get_http_body"},
	{&wkRespNew, webkitLib, "webkit_uri_scheme_response_new"},
	{&wkRespSetStatus, webkitLib, "webkit_uri_scheme_response_set_status"},
	{&wkRespSetType, webkitLib, "webkit_uri_scheme_response_set_content_type"},
	{&wkReqFinish, webkitLib, "webkit_uri_scheme_request_finish_with_response"},
}

// answered is a handler's response waiting for the GTK thread.
type answered struct {
	req  uintptr
	code int
	typ  string
	body []byte
}

// bridge runs the handler off the GTK thread, so an import does not freeze
// the window, and hands each response back through g_idle_add.
type bridge struct {
	h       http.Handler
	mu      sync.Mutex
	next    uintptr
	pending map[uintptr]answered
	finish  uintptr // callback g_idle_add
}

// onRequest runs on the GTK thread for every app:// request of the page.
func (b *bridge) onRequest(req, _ uintptr) uintptr {
	uri := wkReqURI(req)
	method := wkReqMethod(req)
	if method == "" {
		method = http.MethodGet
	}
	body := readStream(wkReqBody(req))
	gObjectRef(req) // la requête doit survivre jusqu'à la réponse, différée

	go func() {
		a := b.serve(method, uri, body)
		a.req = req
		b.mu.Lock()
		b.next++
		id := b.next
		b.pending[id] = a
		b.mu.Unlock()
		gIdleAdd(b.finish, id)
	}()
	return 0
}

// serve runs the handler. An address it cannot parse gets a 400: the page must
// always receive an answer, or it would wait forever.
func (b *bridge) serve(method, uri string, body []byte) answered {
	r, err := http.NewRequest(method, uri, bytes.NewReader(body))
	if err != nil {
		return answered{code: http.StatusBadRequest, typ: "text/plain; charset=utf-8", body: []byte(err.Error())}
	}
	w := httptest.NewRecorder()
	b.h.ServeHTTP(w, r)
	return answered{code: w.Code, typ: w.Header().Get("Content-Type"), body: w.Body.Bytes()}
}

// onFinish runs on the GTK thread and answers one pending request.
func (b *bridge) onFinish(id uintptr) uintptr {
	b.mu.Lock()
	a := b.pending[id]
	delete(b.pending, id)
	b.mu.Unlock()

	var data uintptr
	if len(a.body) > 0 {
		data = gMemdup2(unsafe.Pointer(&a.body[0]), uint64(len(a.body)))
	}
	stream := gMemStreamNew(data, int64(len(a.body)), gFree)
	resp := wkRespNew(stream, int64(len(a.body)))
	wkRespSetStatus(resp, uint32(a.code), 0)
	if a.typ != "" {
		wkRespSetType(resp, a.typ)
	}
	wkReqFinish(a.req, resp)
	gObjectUnref(resp)
	gObjectUnref(stream)
	gObjectUnref(a.req)
	return 0 // G_SOURCE_REMOVE
}

func readStream(s uintptr) []byte {
	if s == 0 {
		return nil
	}
	defer gObjectUnref(s)
	var out bytes.Buffer
	buf := make([]byte, 64<<10)
	for {
		var n uint64
		if !gInputStreamReadAll(s, unsafe.Pointer(&buf[0]), uint64(len(buf)), &n, 0, 0) || n == 0 {
			return out.Bytes()
		}
		out.Write(buf[:n])
	}
}

// Run shows the window and blocks until it is closed. It must be called from the main goroutine.
func Run(opts Options, h http.Handler) error {
	if err := bind(); err != nil {
		return err
	}
	if !gtkInitCheck(0, 0) {
		return ErrNoDisplay
	}

	b := &bridge{h: recovering(h), pending: map[uintptr]answered{}}
	b.finish = purego.NewCallback(b.onFinish)
	quit := purego.NewCallback(func(uintptr) uintptr { gtkMainQuit(); return 0 })

	ctx := wkContextDefault()
	sm := wkSecurityManager(ctx)
	wkSchemeSecure(sm, scheme)
	wkSchemeCORS(sm, scheme)
	wkRegisterScheme(ctx, scheme, purego.NewCallback(b.onRequest), 0, 0)

	win := gtkWindowNew(0)
	gtkWindowSetTitle(win, opts.Title)
	gtkWindowSetSize(win, int32(opts.Width), int32(opts.Height))
	view := wkViewNewWithCtx(ctx)
	gtkContainerAdd(win, view)
	gSignalConnectData(win, "destroy", quit, 0, 0, 0)
	wkViewLoadURI(view, scheme+"://localhost/")
	gtkWidgetShowAll(win)

	if opts.Close != nil {
		go func() { <-opts.Close; gIdleAdd(quit, 0) }()
	}
	gtkMain()
	return nil
}
