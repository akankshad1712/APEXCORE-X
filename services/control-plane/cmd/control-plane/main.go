package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

type Heartbeat struct {
	NodeID string `json:"node_id"`
	Sequence uint64 `json:"sequence"`
	CPUPercent float64 `json:"cpu_percent"`
	MemoryPercent float64 `json:"memory_percent"`
	AgentVersion string `json:"agent_version"`
}
type Node struct {
	NodeID string `json:"node_id"`
	Sequence uint64 `json:"sequence"`
	CPUPercent float64 `json:"cpu_percent"`
	MemoryPercent float64 `json:"memory_percent"`
	AgentVersion string `json:"agent_version"`
	LastSeen time.Time `json:"last_seen"`
	Status string `json:"status"`
}
type Registry struct { mu sync.RWMutex; nodes map[string]Node }
func NewRegistry() *Registry { return &Registry{nodes: map[string]Node{}} }
func (r *Registry) Heartbeat(h Heartbeat) (Node, bool) {
	r.mu.Lock(); defer r.mu.Unlock()
	old, exists := r.nodes[h.NodeID]
	if exists && h.Sequence <= old.Sequence { return old, false }
	n := Node{h.NodeID,h.Sequence,h.CPUPercent,h.MemoryPercent,h.AgentVersion,time.Now().UTC(),"HEALTHY"}
	r.nodes[h.NodeID] = n
	return n, true
}
func (r *Registry) List() []Node {
	r.mu.RLock(); defer r.mu.RUnlock()
	out := make([]Node,0,len(r.nodes))
	for _, n := range r.nodes {
		if time.Since(n.LastSeen) > 20*time.Second { n.Status = "STALE" }
		out = append(out,n)
	}
	sort.Slice(out,func(i,j int)bool{return out[i].NodeID<out[j].NodeID})
	return out
}
func (r *Registry) Get(id string) (Node,bool) {
	for _, n := range r.List() { if n.NodeID==id { return n,true } }
	return Node{},false
}
func writeJSON(w http.ResponseWriter, code int, v any) { w.Header().Set("Content-Type","application/json"); w.WriteHeader(code); _=json.NewEncoder(w).Encode(v) }
func main() {
	reg := NewRegistry()
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz",func(w http.ResponseWriter,_ *http.Request){writeJSON(w,200,map[string]string{"status":"UP"})})
	mux.HandleFunc("/readyz",func(w http.ResponseWriter,_ *http.Request){writeJSON(w,200,map[string]string{"status":"READY"})})
	mux.HandleFunc("/api/v1/nodes",func(w http.ResponseWriter,r *http.Request){
		if r.Method!="GET" { writeJSON(w,405,map[string]string{"error":"method_not_allowed"}); return }
		writeJSON(w,200,map[string]any{"items":reg.List()})
	})
	mux.HandleFunc("/api/v1/nodes/",func(w http.ResponseWriter,r *http.Request){
		if r.Method!="GET" { writeJSON(w,405,map[string]string{"error":"method_not_allowed"}); return }
		id:=strings.TrimPrefix(r.URL.Path,"/api/v1/nodes/")
		n,ok:=reg.Get(id); if !ok { writeJSON(w,404,map[string]string{"error":"node_not_found"}); return }; writeJSON(w,200,n)
	})
	mux.HandleFunc("/api/v1/nodes/heartbeat",func(w http.ResponseWriter,r *http.Request){
		if r.Method!="POST" { writeJSON(w,405,map[string]string{"error":"method_not_allowed"}); return }
		r.Body=http.MaxBytesReader(w,r.Body,1<<20)
		var h Heartbeat
		if err:=json.NewDecoder(r.Body).Decode(&h); err!=nil { writeJSON(w,400,map[string]string{"error":"invalid_json"}); return }
		if strings.TrimSpace(h.NodeID)=="" || h.Sequence==0 || h.CPUPercent<0 || h.CPUPercent>100 || h.MemoryPercent<0 || h.MemoryPercent>100 {
			writeJSON(w,422,map[string]string{"error":"invalid_heartbeat"}); return
		}
		n,accepted:=reg.Heartbeat(h); if !accepted { writeJSON(w,409,map[string]any{"error":"stale_or_duplicate_sequence","current":n.Sequence}); return }
		writeJSON(w,202,map[string]any{"accepted":true,"node":n})
	})
	port:=os.Getenv("PORT"); if port=="" {port="8080"}
	log.Printf("APEXCORE-X control plane listening on :%s",port)
	log.Fatal(http.ListenAndServe(":"+port,mux))
}
