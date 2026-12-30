package io.apexcore.policy;
import org.junit.jupiter.api.Test;
import static org.assertj.core.api.Assertions.assertThat;
class PolicyControllerTest {
  @Test void highResourceUseRequiresApproval() {
    PolicyController c=new PolicyController();
    var response=c.evaluate(new PolicyController.EvaluationRequest("node-1",92,40));
    assertThat(response.getBody().status()).isEqualTo("PENDING_APPROVAL");
  }
  @Test void normalMetricsDoNotRequireApproval() {
    PolicyController c=new PolicyController();
    var response=c.evaluate(new PolicyController.EvaluationRequest("node-1",20,30));
    assertThat(response.getBody().status()).isEqualTo("NO_ACTION");
  }
}
