package main
import "testing"
func TestHeartbeatRejectsDuplicateSequence(t *testing.T) {
	r:=NewRegistry()
	h:=Heartbeat{NodeID:"node-a",Sequence:1,CPUPercent:10,MemoryPercent:20}
	if _,ok:=r.Heartbeat(h); !ok { t.Fatal("first heartbeat rejected") }
	if _,ok:=r.Heartbeat(h); ok { t.Fatal("duplicate sequence accepted") }
}
func TestHeartbeatAcceptsIncreasingSequence(t *testing.T) {
	r:=NewRegistry()
	for i:=uint64(1);i<=3;i++ { if _,ok:=r.Heartbeat(Heartbeat{NodeID:"node-a",Sequence:i}); !ok {t.Fatalf("sequence %d rejected",i)} }
	n,ok:=r.Get("node-a"); if !ok || n.Sequence!=3 {t.Fatalf("unexpected node: %+v",n)}
}
