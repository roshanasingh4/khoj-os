/* A tiny HTTP/1.1 GET for the local services on 127.0.0.1: khoj-policyd's language and khoj-web's high contrast
 * setting. status 0: the service could not be reached. */
#include "osk.h"
#include <string.h>

typedef struct { HttpDone done; gpointer data; GString *buf; GSocketConnection *conn; char *req; } Req;

static void finish(Req *r) {
  int status = 0;
  const char *body = "";
  if (r->buf && g_str_has_prefix(r->buf->str, "HTTP/1.")) {
    status = atoi(r->buf->str + 9);
    const char *b = strstr(r->buf->str, "\r\n\r\n");
    body = b ? b + 4 : "";
  }
  r->done(status, body, r->data);
  if (r->conn) g_object_unref(r->conn);
  if (r->buf) g_string_free(r->buf, TRUE);
  g_free(r->req);
  g_free(r);
}

static void on_read(GObject *src, GAsyncResult *res, gpointer d) {
  Req *r = d;
  GBytes *b = g_input_stream_read_bytes_finish(G_INPUT_STREAM(src), res, NULL);
  if (b && g_bytes_get_size(b) > 0 && r->buf->len < 65536) {
    gsize n;
    const char *p = g_bytes_get_data(b, &n);
    g_string_append_len(r->buf, p, (gssize)n);
    g_bytes_unref(b);
    g_input_stream_read_bytes_async(G_INPUT_STREAM(src), 4096, G_PRIORITY_DEFAULT, NULL, on_read, r);
    return;
  }
  if (b) g_bytes_unref(b);
  finish(r);
}

static void on_written(GObject *src, GAsyncResult *res, gpointer d) {
  Req *r = d;
  if (!g_output_stream_write_all_finish(G_OUTPUT_STREAM(src), res, NULL, NULL)) { finish(r); return; }
  r->buf = g_string_new(NULL);
  g_input_stream_read_bytes_async(g_io_stream_get_input_stream(G_IO_STREAM(r->conn)), 4096, G_PRIORITY_DEFAULT,
                                  NULL, on_read, r);
}

static void on_connect(GObject *src, GAsyncResult *res, gpointer d) {
  Req *r = d;
  r->conn = g_socket_client_connect_to_host_finish(G_SOCKET_CLIENT(src), res, NULL);
  g_object_unref(src);
  if (!r->conn) { finish(r); return; }
  g_output_stream_write_all_async(g_io_stream_get_output_stream(G_IO_STREAM(r->conn)), r->req, strlen(r->req),
                                  G_PRIORITY_DEFAULT, NULL, on_written, r);
}

void http_get(int port, const char *path, HttpDone done, gpointer data) {
  Req *r = g_new0(Req, 1);
  r->done = done;
  r->data = data;
  r->req = g_strdup_printf("GET %s HTTP/1.1\r\nHost: 127.0.0.1:%d\r\nConnection: close\r\n\r\n", path, port);
  GSocketClient *c = g_socket_client_new();
  g_socket_client_set_timeout(c, 3);
  g_autofree char *hp = g_strdup_printf("127.0.0.1:%d", port);
  g_socket_client_connect_to_host_async(c, hp, (guint16)port, NULL, on_connect, r);
}
