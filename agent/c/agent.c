#define _POSIX_C_SOURCE 200809L
#include <curl/curl.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

static volatile sig_atomic_t running = 1;
static void stop_agent(int signal_number) { (void)signal_number; running = 0; }

static void usage(const char *name) {
  fprintf(stderr, "Usage: %s --url BASE_URL --node-id ID [--interval SECONDS]\n", name);
}

int main(int argc, char **argv) {
  const char *base_url = "http://localhost:8080";
  const char *node_id = "edge-local-01";
  int interval = 5;
  for (int i=1; i<argc; i++) {
    if (!strcmp(argv[i],"--url") && i+1<argc) base_url=argv[++i];
    else if (!strcmp(argv[i],"--node-id") && i+1<argc) node_id=argv[++i];
    else if (!strcmp(argv[i],"--interval") && i+1<argc) interval=atoi(argv[++i]);
    else { usage(argv[0]); return 2; }
  }
  if (interval < 1 || interval > 3600 || strlen(node_id)==0 || strlen(node_id)>100) {
    fprintf(stderr,"Invalid interval or node id\n"); return 2;
  }
  char endpoint[512];
  if (snprintf(endpoint,sizeof(endpoint),"%s/api/v1/nodes/heartbeat",base_url) >= (int)sizeof(endpoint)) {
    fprintf(stderr,"URL too long\n"); return 2;
  }
  signal(SIGINT,stop_agent); signal(SIGTERM,stop_agent);
  if (curl_global_init(CURL_GLOBAL_DEFAULT) != CURLE_OK) return 1;
  CURL *curl=curl_easy_init();
  if (!curl) { curl_global_cleanup(); return 1; }
  unsigned long sequence=0;
  while (running) {
    sequence++;
    char payload[1024];
    /* Demo metrics are deterministic placeholders; replace with OS telemetry collectors for real fleet use. */
    snprintf(payload,sizeof(payload),
      "{\"node_id\":\"%s\",\"sequence\":%lu,\"cpu_percent\":12.5,\"memory_percent\":34.0,\"agent_version\":\"0.1.0\"}",
      node_id,sequence);
    struct curl_slist *headers=NULL;
    headers=curl_slist_append(headers,"Content-Type: application/json");
    curl_easy_setopt(curl,CURLOPT_URL,endpoint);
    curl_easy_setopt(curl,CURLOPT_HTTPHEADER,headers);
    curl_easy_setopt(curl,CURLOPT_POSTFIELDS,payload);
    curl_easy_setopt(curl,CURLOPT_TIMEOUT,4L);
    CURLcode result=curl_easy_perform(curl);
    long status=0; curl_easy_getinfo(curl,CURLINFO_RESPONSE_CODE,&status);
    if (result==CURLE_OK && status>=200 && status<300)
      printf("heartbeat accepted: node=%s sequence=%lu\n",node_id,sequence);
    else
      fprintf(stderr,"heartbeat failed: curl=%s http=%ld\n",curl_easy_strerror(result),status);
    curl_slist_free_all(headers);
    for (int s=0;s<interval && running;s++) sleep(1);
  }
  curl_easy_cleanup(curl); curl_global_cleanup();
  puts("agent stopped cleanly");
  return 0;
}
