package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.Transaction;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.AccountResponse;
import finki.diplomska.BankingSystem.model.dto.BalanceResponse;
import finki.diplomska.BankingSystem.model.dto.TransactionResponse;
import finki.diplomska.BankingSystem.model.enums.AccountStatus;
import finki.diplomska.BankingSystem.model.enums.AccountType;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.exceptions.BadRequestException;
import finki.diplomska.BankingSystem.model.exceptions.ForbiddenException;
import finki.diplomska.BankingSystem.model.exceptions.NotFoundException;
import finki.diplomska.BankingSystem.repository.AccountRepository;
import finki.diplomska.BankingSystem.repository.TransactionRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.time.Instant;
import java.time.temporal.ChronoUnit;
import java.util.Locale;
import java.util.UUID;

@Service
@RequiredArgsConstructor
public class AccountService {
    private static final String DEFAULT_CURRENCY = "MKD";
    private static final int MAX_PAGE_SIZE = 100;

    private final AccountRepository accountRepository;
    private final TransactionRepository transactionRepository;

    @Transactional
    public AccountResponse openAccount(AccountType accountType, String currency, User currentUser) {
        if (accountType == null) {
            throw new BadRequestException("Account type is required");
        }

        Account account = new Account();
        account.setUser(currentUser);
        account.setAccountNumber(generateAccountNumber());
        account.setAccountType(accountType);
        account.setCurrency(normalizeCurrency(currency));
        account.setBalance(BigDecimal.ZERO);
        account.setStatus(AccountStatus.ACTIVE);

        return toResponse(accountRepository.save(account));
    }

    @Transactional(readOnly = true)
    public AccountResponse getAccount(Long id, User currentUser) {
        return toResponse(getAuthorizedAccount(id, currentUser));
    }

    @Transactional(readOnly = true)
    public BalanceResponse getBalance(Long id, User currentUser) {
        Account account = getAuthorizedAccount(id, currentUser);
        return new BalanceResponse(account.getId(), account.getBalance(), account.getCurrency());
    }

    @Transactional(readOnly = true)
    public Page<TransactionResponse> getStatement(Long id, int page, int size, User currentUser) {
        Account account = getAuthorizedAccount(id, currentUser);
        Instant from = Instant.now().minus(30, ChronoUnit.DAYS);

        return transactionRepository
                .findByAccountIdAndCreatedAtAfterOrderByCreatedAtDesc(
                        account.getId(),
                        from,
                        PageRequest.of(normalizePage(page), normalizeSize(size))
                )
                .map(this::toTransactionResponse);
    }

    private Account getAuthorizedAccount(Long id, User currentUser) {
        Account account = accountRepository.findById(id)
                .orElseThrow(() -> new NotFoundException("Account not found"));

        if (!account.getUser().getId().equals(currentUser.getId()) && currentUser.getRole() != Role.ADMIN) {
            throw new ForbiddenException("You can only access your own accounts");
        }

        return account;
    }

    private String generateAccountNumber() {
        String accountNumber;
        do {
            accountNumber = "ACC" + UUID.randomUUID().toString()
                    .replace("-", "")
                    .substring(0, 16)
                    .toUpperCase(Locale.ROOT);
        } while (accountRepository.existsByAccountNumber(accountNumber));

        return accountNumber;
    }

    private String normalizeCurrency(String currency) {
        if (currency == null || currency.isBlank()) {
            return DEFAULT_CURRENCY;
        }

        String normalized = currency.trim().toUpperCase(Locale.ROOT);
        if (normalized.length() != 3) {
            throw new BadRequestException("Currency must be a 3-letter code");
        }

        return normalized;
    }

    private int normalizePage(int page) {
        return Math.max(page, 0);
    }

    private int normalizeSize(int size) {
        if (size < 1) {
            return 20;
        }
        return Math.min(size, MAX_PAGE_SIZE);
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

    private TransactionResponse toTransactionResponse(Transaction transaction) {
        return new TransactionResponse(
                transaction.getId(),
                transaction.getAccount().getId(),
                transaction.getType(),
                transaction.getDirection(),
                transaction.getAmount(),
                transaction.getCurrency(),
                transaction.getStatus(),
                transaction.getReference(),
                transaction.getDescription(),
                transaction.getCreatedAt()
        );
    }
}
