package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.Transaction;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.TransactionResponse;
import finki.diplomska.BankingSystem.model.enums.AccountStatus;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.TransactionDirection;
import finki.diplomska.BankingSystem.model.enums.TransactionStatus;
import finki.diplomska.BankingSystem.model.enums.TransactionType;
import finki.diplomska.BankingSystem.model.exceptions.BadRequestException;
import finki.diplomska.BankingSystem.model.exceptions.ForbiddenException;
import finki.diplomska.BankingSystem.model.exceptions.NotFoundException;
import finki.diplomska.BankingSystem.repository.AccountRepository;
import finki.diplomska.BankingSystem.repository.TransactionRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Sort;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.util.Locale;
import java.util.Map;
import java.util.UUID;

@Service
@RequiredArgsConstructor
public class TransactionService {
    private static final int MAX_PAGE_SIZE = 100;

    private final AccountRepository accountRepository;
    private final TransactionRepository transactionRepository;
    private final AuditService auditService;
    private final FraudService fraudService;

    @Transactional
    public TransactionResponse deposit(
            Long accountId,
            BigDecimal amount,
            String currency,
            String description,
            User currentUser
    ) {
        Account account = getLockedAuthorizedAccount(accountId, currentUser);
        BigDecimal normalizedAmount = validateAmount(amount);
        String normalizedCurrency = normalizeCurrency(currency, account);

        account.setBalance(account.getBalance().add(normalizedAmount));
        Transaction transaction = saveTransaction(
                account,
                TransactionType.DEPOSIT,
                TransactionDirection.CREDIT,
                normalizedAmount,
                normalizedCurrency,
                description
        );

        auditMoneyMovement(currentUser, "TRANSACTION_DEPOSIT", transaction);
        fraudService.reviewIfRequired(transaction);

        return toResponse(transaction);
    }

    @Transactional
    public TransactionResponse withdraw(
            Long accountId,
            BigDecimal amount,
            String currency,
            String description,
            User currentUser
    ) {
        Account account = getLockedAuthorizedAccount(accountId, currentUser);
        BigDecimal normalizedAmount = validateAmount(amount);
        String normalizedCurrency = normalizeCurrency(currency, account);

        if (account.getBalance().compareTo(normalizedAmount) < 0) {
            throw new BadRequestException("Insufficient funds");
        }

        account.setBalance(account.getBalance().subtract(normalizedAmount));
        Transaction transaction = saveTransaction(
                account,
                TransactionType.WITHDRAWAL,
                TransactionDirection.DEBIT,
                normalizedAmount,
                normalizedCurrency,
                description
        );

        auditMoneyMovement(currentUser, "TRANSACTION_WITHDRAWAL", transaction);
        fraudService.reviewIfRequired(transaction);

        return toResponse(transaction);
    }

    @Transactional(readOnly = true)
    public TransactionResponse getTransaction(Long id, User currentUser) {
        Transaction transaction = transactionRepository.findById(id)
                .orElseThrow(() -> new NotFoundException("Transaction not found"));

        authorizeAccount(transaction.getAccount(), currentUser);
        return toResponse(transaction);
    }

    @Transactional(readOnly = true)
    public Page<TransactionResponse> listTransactions(
            Long accountId,
            int page,
            int size,
            User currentUser
    ) {
        PageRequest pageRequest = PageRequest.of(
                normalizePage(page),
                normalizeSize(size),
                Sort.by(Sort.Direction.DESC, "createdAt")
        );

        if (accountId != null) {
            Account account = accountRepository.findById(accountId)
                    .orElseThrow(() -> new NotFoundException("Account not found"));
            authorizeAccount(account, currentUser);

            return transactionRepository
                    .findByAccountIdOrderByCreatedAtDesc(accountId, pageRequest)
                    .map(this::toResponse);
        }

        if (currentUser.getRole() == Role.ADMIN) {
            return transactionRepository.findAll(pageRequest).map(this::toResponse);
        }

        return transactionRepository
                .findByAccountUserIdOrderByCreatedAtDesc(currentUser.getId(), pageRequest)
                .map(this::toResponse);
    }

    private Account getLockedAuthorizedAccount(Long accountId, User currentUser) {
        if (accountId == null) {
            throw new BadRequestException("Account id is required");
        }

        Account account = accountRepository.findByIdForUpdate(accountId)
                .orElseThrow(() -> new NotFoundException("Account not found"));
        authorizeAccount(account, currentUser);

        if (account.getStatus() != AccountStatus.ACTIVE) {
            throw new BadRequestException("Account is not active");
        }

        return account;
    }

    private void authorizeAccount(Account account, User currentUser) {
        if (!account.getUser().getId().equals(currentUser.getId()) && currentUser.getRole() != Role.ADMIN) {
            throw new ForbiddenException("You can only access your own account transactions");
        }
    }

    private BigDecimal validateAmount(BigDecimal amount) {
        if (amount == null || amount.compareTo(BigDecimal.ZERO) <= 0) {
            throw new BadRequestException("Amount must be greater than zero");
        }

        return amount;
    }

    private String normalizeCurrency(String currency, Account account) {
        if (currency == null || currency.isBlank()) {
            return account.getCurrency();
        }

        String normalized = currency.trim().toUpperCase(Locale.ROOT);
        if (!normalized.equals(account.getCurrency())) {
            throw new BadRequestException("Currency must match the account currency");
        }

        return normalized;
    }

    private Transaction saveTransaction(
            Account account,
            TransactionType type,
            TransactionDirection direction,
            BigDecimal amount,
            String currency,
            String description
    ) {
        Transaction transaction = new Transaction();
        transaction.setAccount(account);
        transaction.setType(type);
        transaction.setDirection(direction);
        transaction.setAmount(amount);
        transaction.setCurrency(currency);
        transaction.setStatus(TransactionStatus.SUCCESS);
        transaction.setReference(UUID.randomUUID());
        transaction.setDescription(description);

        return transactionRepository.save(transaction);
    }

    private void auditMoneyMovement(User currentUser, String action, Transaction transaction) {
        auditService.log(
                currentUser.getId(),
                action,
                "TRANSACTION",
                transaction.getId(),
                Map.of(
                        "accountId", transaction.getAccount().getId(),
                        "amount", transaction.getAmount().toPlainString(),
                        "currency", transaction.getCurrency(),
                        "reference", transaction.getReference().toString()
                )
        );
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

    private TransactionResponse toResponse(Transaction transaction) {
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
