package finki.diplomska.BankingSystem.controller;

import finki.diplomska.BankingSystem.model.dto.FraudCheckResponse;
import finki.diplomska.BankingSystem.model.enums.FraudDecision;
import finki.diplomska.BankingSystem.service.FraudReviewService;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.Page;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/fraud-checks")
@RequiredArgsConstructor
public class FraudCheckController {
    private final FraudReviewService fraudReviewService;

    @GetMapping
    public ResponseEntity<Page<FraudCheckResponse>> listFraudChecks(
            @RequestParam(required = false) FraudDecision decision,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size
    ) {
        return ResponseEntity.ok(fraudReviewService.listFraudChecks(decision, page, size));
    }
}
