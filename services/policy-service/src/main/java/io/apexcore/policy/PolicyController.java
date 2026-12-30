package io.apexcore.policy;

import jakarta.validation.Valid;
import jakarta.validation.constraints.*;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;
import java.time.Instant;
import java.util.*;
import java.util.concurrent.ConcurrentHashMap;

@RestController
@RequestMapping("/api/v1")
public class PolicyController {
  public record EvaluationRequest(@NotBlank String node_id, @DecimalMin("0.0") @DecimalMax("100.0") double cpu_percent,
      @DecimalMin("0.0") @DecimalMax("100.0") double memory_percent) {}
  public record Decision(String decision_id, String node_id, String status, String reason, Instant created_at, Instant approved_at) {}
  private final Map<String,Decision> decisions = new ConcurrentHashMap<>();
  private final List<Map<String,Object>> audit = Collections.synchronizedList(new ArrayList<>());

  @PostMapping("/policies/evaluate")
  public ResponseEntity<Decision> evaluate(@Valid @RequestBody EvaluationRequest request) {
    boolean risk = request.cpu_percent() >= 85 || request.memory_percent() >= 85;
    String id = UUID.randomUUID().toString();
    Decision d = new Decision(id, request.node_id(), risk ? "PENDING_APPROVAL" : "NO_ACTION",
        risk ? "Resource threshold exceeded; operator review required" : "Metrics within configured thresholds", Instant.now(), null);
    decisions.put(id,d); record("POLICY_EVALUATED",id,request.node_id(),d.status());
    return ResponseEntity.accepted().body(d);
  }

  @PostMapping("/policies/{id}/approve")
  public ResponseEntity<?> approve(@PathVariable String id) {
    Decision old=decisions.get(id);
    if(old==null) return ResponseEntity.notFound().build();
    if(!old.status().equals("PENDING_APPROVAL")) return ResponseEntity.status(409).body(Map.of("error","decision_not_pending"));
    Decision updated=new Decision(old.decision_id(),old.node_id(),"APPROVED",old.reason(),old.created_at(),Instant.now());
    decisions.put(id,updated); record("DECISION_APPROVED",id,old.node_id(),"APPROVED");
    return ResponseEntity.ok(updated);
  }

  @GetMapping("/audit")
  public List<Map<String,Object>> audit() { synchronized(audit) { return List.copyOf(audit); } }

  private void record(String type,String id,String node,String status) {
    audit.add(Map.of("event_type",type,"decision_id",id,"node_id",node,"status",status,"occurred_at",Instant.now().toString()));
  }
}
