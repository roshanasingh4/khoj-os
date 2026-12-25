/* A minimal HTTP/1.1 client for the local services on 127.0.0.1 (policyd, khoj-web). Each request runs on a worker
 * thread with a short timeout, so a slow service never freezes the taskbar. */
#include "shell.h"
#include <stdlib.h>
#include <string.h>

typedef struct {
  char *method, *path, *body;
  int port;
  HttpDone done;
  gpointer data;
  int status;
  char *resp;
} Req;

static void req_free(Req *r) {
  g_free(r->method); g_free(r->path); g_free(r->body); g_free(r->resp);
  g_free(r);
}

static void run(GTask *task, gpointer src, gpointer data, GCancellable *c) {
  (void)src; (void)c;
  Req *r = data;
  GSocketClient *cl = g_socket_client_new();
  g_socket_client_set_timeout(cl, 4);
  GSocketConnection *conn = g_socket_client_connect_to_host(cl, "127.0.0.1", (guint16)r->port, NULL, NULL);
  g_object_unref(cl);
  if (!conn) { g_task_return_boolean(task, TRUE); return; }
  GString *q = g_string_new(NULL);
  g_string_append_printf(q, "%s %s HTTP/1.1\r\nHost: 127.0.0.1:%d\r\nConnection: close\r\nAccept: application/json\r\n",
                         r->method, r->path, r->port);
  if (r->body)
    g_string_append_printf(q, "Content-Type: application/json\r\nContent-Length: %zu\r\n", strlen(r->body));
  g_string_append(q, "\r\n");
  if (r->body) g_string_append(q, r->body);
  GOutputStream *out = g_io_stream_get_output_stream(G_IO_STREAM(conn));
  GInputStream *in = g_io_stream_get_input_stream(G_IO_STREAM(conn));
  gboolean ok = g_output_stream_write_all(out, q->str, q->len, NULL, NULL, NULL);
  g_string_free(q, TRUE);
  GString *resp = g_string_new(NULL);
  if (ok) {
    char buf[4096];
    gssize n;
    while ((n = g_input_stream_read(in, buf, sizeof buf, NULL, NULL)) > 0 && resp->len < (1 << 20))
      g_string_append_len(resp, buf, n);
  }
  g_io_stream_close(G_IO_STREAM(conn), NULL, NULL);
  g_object_unref(conn);
  int status = 0;
  if (g_str_has_prefix(resp->str, "HTTP/1.")) status = atoi(resp->str + 9);
  const char *b = strstr(resp->str, "\r\n\r\n");
  r->status = status;
  r->resp = g_strdup(b ? b + 4 : "");
  /* Chunked bodies: only the small JSON answers of our own services, so join the chunks naively. */
  if (strstr(resp->str, "Transfer-Encoding: chunked") || strstr(resp->str, "transfer-encoding: chunked")) {
    GString *j = g_string_new(NULL);
    const char *p = r->resp;
    while (*p) {
      long len = strtol(p, NULL, 16);
      const char *nl = strstr(p, "\r\n");
      if (len <= 0 || !nl) break;
      g_string_append_len(j, nl + 2, len);
      p = nl + 2 + len;
      if (g_str_has_prefix(p, "\r\n")) p += 2;
    }
    g_free(r->resp);
    r->resp = g_string_free(j, FALSE);
  }
  g_string_free(resp, TRUE);
  g_task_return_boolean(task, TRUE);
}

static void finished(GObject *src, GAsyncResult *res, gpointer d) {
  (void)src; (void)d;
  Req *r = g_task_get_task_data(G_TASK(res));
  if (r->done) r->done(r->status, r->resp ? r->resp : "", r->data);
}

void http_request(const char *method, int port, const char *path, const char *json_body, HttpDone done, gpointer data) {
  Req *r = g_new0(Req, 1);
  r->method = g_strdup(method);
  r->path = g_strdup(path);
  r->body = g_strdup(json_body);
  r->port = port;
  r->done = done;
  r->data = data;
  GTask *t = g_task_new(NULL, NULL, finished, NULL);
  g_task_set_task_data(t, r, (GDestroyNotify)req_free);
  g_task_run_in_thread(t, run);
  g_object_unref(t);
}
