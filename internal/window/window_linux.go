package window

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"net/url"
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

// bind loads GTK and WebKit. Any missing library means WebKit is not installed.
func bind() error {
	bindOnce.Do(func() {
		libs := map[string]uintptr{}
		for _, name := range []string{
			"libgtk-3.so.0", "libgobject-2.0.so.0", "libglib-2.0.so.0",
			"libgio-2.0.so.0", "libwebkit2gtk-4.1.so.0",
		} {
			h, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				bindErr = ErrWebKitMissing
				return
			}
			libs[name] = h
		}
		gtk, gobj, glib := libs["libgtk-3.so.0"], libs["libgobject-2.0.so.0"], libs["libglib-2.0.so.0"]
		gio, wk := libs["libgio-2.0.so.0"], libs["libwebkit2gtk-4.1.so.0"]

		purego.RegisterLibFunc(&gtkInitCheck, gtk, "gtk_init_check")
		purego.RegisterLibFunc(&gtkWindowNew, gtk, "gtk_window_new")
		purego.RegisterLibFunc(&gtkWindowSetTitle, gtk, "gtk_window_set_title")
		purego.RegisterLibFunc(&gtkWindowSetSize, gtk, "gtk_window_set_default_size")
		purego.RegisterLibFunc(&gtkContainerAdd, gtk, "gtk_container_add")
		purego.RegisterLibFunc(&gtkWidgetShowAll, gtk, "gtk_widget_show_all")
		purego.RegisterLibFunc(&gtkMain, gtk, "gtk_main")
		purego.RegisterLibFunc(&gtkMainQuit, gtk, "gtk_main_quit")
		purego.RegisterLibFunc(&gSignalConnectData, gobj, "g_signal_connect_data")
		purego.RegisterLibFunc(&gObjectRef, gobj, "g_object_ref")
		purego.RegisterLibFunc(&gObjectUnref, gobj, "g_object_unref")
		purego.RegisterLibFunc(&gIdleAdd, glib, "g_idle_add")
		purego.RegisterLibFunc(&gMemdup2, glib, "g_memdup2")
		purego.RegisterLibFunc(&gMemStreamNew, gio, "g_memory_input_stream_new_from_data")
		purego.RegisterLibFunc(&gInputStreamReadAll, gio, "g_input_stream_read_all")
		if gFree, bindErr = purego.Dlsym(glib, "g_free"); bindErr != nil {
			return
		}

		purego.RegisterLibFunc(&wkContextDefault, wk, "webkit_web_context_get_default")
		purego.RegisterLibFunc(&wkRegisterScheme, wk, "webkit_web_context_register_uri_scheme")
		purego.RegisterLibFunc(&wkSecurityManager, wk, "webkit_web_context_get_security_manager")
		purego.RegisterLibFunc(&wkSchemeCORS, wk, "webkit_security_manager_register_uri_scheme_as_cors_enabled")
		purego.RegisterLibFunc(&wkSchemeSecure, wk, "webkit_security_manager_register_uri_scheme_as_secure")
		purego.RegisterLibFunc(&wkViewNewWithCtx, wk, "webkit_web_view_new_with_context")
		purego.RegisterLibFunc(&wkViewLoadURI, wk, "webkit_web_view_load_uri")
		purego.RegisterLibFunc(&wkReqURI, wk, "webkit_uri_scheme_request_get_uri")
		purego.RegisterLibFunc(&wkReqMethod, wk, "webkit_uri_scheme_request_get_http_method")
		purego.RegisterLibFunc(&wkReqBody, wk, "webkit_uri_scheme_request_get_http_body")
		purego.RegisterLibFunc(&wkRespNew, wk, "webkit_uri_scheme_response_new")
		purego.RegisterLibFunc(&wkRespSetStatus, wk, "webkit_uri_scheme_response_set_status")
		purego.RegisterLibFunc(&wkRespSetType, wk, "webkit_uri_scheme_response_set_content_type")
		purego.RegisterLibFunc(&wkReqFinish, wk, "webkit_uri_scheme_request_finish_with_response")
	})
	return bindErr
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
	u, err := url.Parse(wkReqURI(req))
	if err != nil {
		u = &url.URL{Path: "/"}
	}
	method := wkReqMethod(req)
	if method == "" {
		method = http.MethodGet
	}
	body := readStream(wkReqBody(req))
	gObjectRef(req) // la requête doit survivre jusqu'à la réponse, différée

	go func() {
		w := httptest.NewRecorder()
		b.h.ServeHTTP(w, httptest.NewRequest(method, u.RequestURI(), bytes.NewReader(body)))
		b.mu.Lock()
		b.next++
		id := b.next
		b.pending[id] = answered{req: req, code: w.Code, typ: w.Header().Get("Content-Type"), body: w.Body.Bytes()}
		b.mu.Unlock()
		gIdleAdd(b.finish, id)
	}()
	return 0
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

	b := &bridge{h: h, pending: map[uintptr]answered{}}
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
