package finki.diplomska.BankingSystem.controller;

import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.TransferRequest;
import finki.diplomska.BankingSystem.model.dto.TransferResponse;
import finki.diplomska.BankingSystem.service.TransferService;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/transfers")
@RequiredArgsConstructor
public class TransferController {
    private final TransferService transferService;

    @PostMapping
    public ResponseEntity<TransferResponse> transfer(
            @RequestBody TransferRequest request,
            @AuthenticationPrincipal User currentUser
    ) {
        return ResponseEntity.ok(transferService.transfer(
                request.fromAccountId(),
                request.toAccountId(),
                request.amount(),
                request.currency(),
                request.description(),
                currentUser
        ));
    }
}
