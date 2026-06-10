package finki.diplomska.BankingSystem.controller;

import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.PurchaseRequest;
import finki.diplomska.BankingSystem.model.dto.PurchaseResponse;
import finki.diplomska.BankingSystem.service.PurchaseService;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/purchases")
@RequiredArgsConstructor
public class PurchaseController {
    private final PurchaseService purchaseService;

    @PostMapping
    public ResponseEntity<PurchaseResponse> purchase(
            @RequestBody PurchaseRequest request,
            @AuthenticationPrincipal User currentUser
    ) {
        return ResponseEntity.ok(purchaseService.purchase(
                request.accountId(),
                request.merchantId(),
                request.amount(),
                request.currency(),
                request.description(),
                currentUser
        ));
    }
}
