package finki.diplomska.BankingSystem.controller;

import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.AccountResponse;
import finki.diplomska.BankingSystem.model.dto.BalanceResponse;
import finki.diplomska.BankingSystem.model.dto.OpenAccountRequest;
import finki.diplomska.BankingSystem.model.dto.TransactionResponse;
import finki.diplomska.BankingSystem.service.AccountService;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.Page;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.annotation.AuthenticationPrincipal;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

@RestController
@RequestMapping("/api/v1/accounts")
@RequiredArgsConstructor
public class AccountController {
    private final AccountService accountService;

    @PostMapping
    public ResponseEntity<AccountResponse> openAccount(
            @RequestBody OpenAccountRequest request,
            @AuthenticationPrincipal User currentUser
    ) {
        return ResponseEntity.ok(accountService.openAccount(
                request.accountType(),
                request.currency(),
                currentUser
        ));
    }

    @GetMapping("/{id}")
    public ResponseEntity<AccountResponse> getAccount(
            @PathVariable Long id,
            @AuthenticationPrincipal User currentUser
    ) {
        return ResponseEntity.ok(accountService.getAccount(id, currentUser));
    }

    @GetMapping("/{id}/balance")
    public ResponseEntity<BalanceResponse> getBalance(
            @PathVariable Long id,
            @AuthenticationPrincipal User currentUser
    ) {
        return ResponseEntity.ok(accountService.getBalance(id, currentUser));
    }

    @GetMapping("/{id}/statement")
    public ResponseEntity<Page<TransactionResponse>> getStatement(
            @PathVariable Long id,
            @RequestParam(defaultValue = "0") int page,
            @RequestParam(defaultValue = "20") int size,
            @AuthenticationPrincipal User currentUser
    ) {
        return ResponseEntity.ok(accountService.getStatement(id, page, size, currentUser));
    }
}
