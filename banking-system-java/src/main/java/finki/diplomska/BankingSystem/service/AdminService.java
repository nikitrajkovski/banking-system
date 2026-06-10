package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.AccountResponse;
import finki.diplomska.BankingSystem.model.dto.AdminStatsResponse;
import finki.diplomska.BankingSystem.model.enums.AccountStatus;
import finki.diplomska.BankingSystem.model.exceptions.NotFoundException;
import finki.diplomska.BankingSystem.repository.AccountRepository;
import finki.diplomska.BankingSystem.repository.AuditLogRepository;
import finki.diplomska.BankingSystem.repository.FraudCheckRepository;
import finki.diplomska.BankingSystem.repository.MerchantRepository;
import finki.diplomska.BankingSystem.repository.PurchaseRepository;
import finki.diplomska.BankingSystem.repository.TransactionRepository;
import finki.diplomska.BankingSystem.repository.TransferRepository;
import finki.diplomska.BankingSystem.repository.UserRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.util.Map;

@Service
@RequiredArgsConstructor
public class AdminService {
    private final UserRepository userRepository;
    private final AccountRepository accountRepository;
    private final TransactionRepository transactionRepository;
    private final TransferRepository transferRepository;
    private final MerchantRepository merchantRepository;
    private final PurchaseRepository purchaseRepository;
    private final FraudCheckRepository fraudCheckRepository;
    private final AuditLogRepository auditLogRepository;
    private final AuditService auditService;

    @Transactional
    public AccountResponse freezeAccount(Long accountId, User currentUser) {
        return updateAccountStatus(accountId, AccountStatus.FROZEN, "ACCOUNT_FREEZE", currentUser);
    }

    @Transactional
    public AccountResponse activateAccount(Long accountId, User currentUser) {
        return updateAccountStatus(accountId, AccountStatus.ACTIVE, "ACCOUNT_ACTIVATE", currentUser);
    }

    @Transactional(readOnly = true)
    public AdminStatsResponse getStats() {
        return new AdminStatsResponse(
                userRepository.count(),
                accountRepository.count(),
                transactionRepository.count(),
                transferRepository.count(),
                merchantRepository.count(),
                purchaseRepository.count(),
                fraudCheckRepository.count(),
                auditLogRepository.count()
        );
    }

    private AccountResponse updateAccountStatus(
            Long accountId,
            AccountStatus status,
            String action,
            User currentUser
    ) {
        Account account = accountRepository.findById(accountId)
                .orElseThrow(() -> new NotFoundException("Account not found"));
        account.setStatus(status);
        Account saved = accountRepository.save(account);

        auditService.log(
                currentUser.getId(),
                action,
                "ACCOUNT",
                saved.getId(),
                Map.of("status", status.name())
        );

        return toResponse(saved);
    }

    private AccountResponse toResponse(Account account) {
        return new AccountResponse(
                account.getId(),
                account.getUser().getId(),
                account.getAccountNumber(),
                account.getAccountType(),
                account.getBalance(),
                account.getCurrency(),
                account.getStatus(),
                account.getVersion(),
                account.getCreatedAt()
        );
    }
}
