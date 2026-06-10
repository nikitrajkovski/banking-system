package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.Transaction;
import finki.diplomska.BankingSystem.model.Transfer;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.TransferResponse;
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
import finki.diplomska.BankingSystem.repository.TransferRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.util.Locale;
import java.util.Map;
import java.util.UUID;

@Service
@RequiredArgsConstructor
public class TransferService {
    private final AccountRepository accountRepository;
    private final TransactionRepository transactionRepository;
    private final TransferRepository transferRepository;
    private final AuditService auditService;
    private final FraudService fraudService;

    @Transactional
    public TransferResponse transfer(
            Long fromAccountId,
            Long toAccountId,
            BigDecimal amount,
            String currency,
            String description,
            User currentUser
    ) {
        validateAccountIds(fromAccountId, toAccountId);
        BigDecimal normalizedAmount = validateAmount(amount);

        LockedAccounts lockedAccounts = lockAccounts(fromAccountId, toAccountId);
        Account fromAccount = lockedAccounts.fromAccount();
        Account toAccount = lockedAccounts.toAccount();

        authorizeSourceAccount(fromAccount, currentUser);
        validateActive(fromAccount, "Source account is not active");
        validateActive(toAccount, "Target account is not active");
        String normalizedCurrency = normalizeCurrency(currency, fromAccount, toAccount);

        if (fromAccount.getBalance().compareTo(normalizedAmount) < 0) {
            throw new BadRequestException("Insufficient funds");
        }

        fromAccount.setBalance(fromAccount.getBalance().subtract(normalizedAmount));
        toAccount.setBalance(toAccount.getBalance().add(normalizedAmount));

        UUID transferReference = UUID.randomUUID();
        Transaction debit = saveTransaction(
                fromAccount,
                TransactionDirection.DEBIT,
                normalizedAmount,
                normalizedCurrency,
                description
        );
        Transaction credit = saveTransaction(
                toAccount,
                TransactionDirection.CREDIT,
                normalizedAmount,
                normalizedCurrency,
                description
        );

        Transfer transfer = saveTransfer(fromAccount, toAccount, normalizedAmount, normalizedCurrency, transferReference);
        auditTransfer(currentUser, transfer, debit, credit);
        fraudService.reviewIfRequired(debit);

        return toResponse(transfer);
    }

    private LockedAccounts lockAccounts(Long fromAccountId, Long toAccountId) {
        Long firstId = Math.min(fromAccountId, toAccountId);
        Long secondId = Math.max(fromAccountId, toAccountId);

        Account first = accountRepository.findByIdForUpdate(firstId)
                .orElseThrow(() -> new NotFoundException("Account not found"));
        Account second = accountRepository.findByIdForUpdate(secondId)
                .orElseThrow(() -> new NotFoundException("Account not found"));

        if (first.getId().equals(fromAccountId)) {
            return new LockedAccounts(first, second);
        }

        return new LockedAccounts(second, first);
    }

    private void validateAccountIds(Long fromAccountId, Long toAccountId) {
        if (fromAccountId == null || toAccountId == null) {
            throw new BadRequestException("Both account ids are required");
        }

        if (fromAccountId.equals(toAccountId)) {
            throw new BadRequestException("Cannot transfer to the same account");
        }
    }

    private BigDecimal validateAmount(BigDecimal amount) {
        if (amount == null || amount.compareTo(BigDecimal.ZERO) <= 0) {
            throw new BadRequestException("Amount must be greater than zero");
        }

        return amount;
    }

    private void authorizeSourceAccount(Account fromAccount, User currentUser) {
        if (!fromAccount.getUser().getId().equals(currentUser.getId()) && currentUser.getRole() != Role.ADMIN) {
            throw new ForbiddenException("You can only transfer from your own account");
        }
    }

    private void validateActive(Account account, String message) {
        if (account.getStatus() != AccountStatus.ACTIVE) {
            throw new BadRequestException(message);
        }
    }

    private String normalizeCurrency(String currency, Account fromAccount, Account toAccount) {
        String normalized = currency == null || currency.isBlank()
                ? fromAccount.getCurrency()
                : currency.trim().toUpperCase(Locale.ROOT);

        if (!normalized.equals(fromAccount.getCurrency()) || !normalized.equals(toAccount.getCurrency())) {
            throw new BadRequestException("Currency must match both account currencies");
        }

        return normalized;
    }

    private Transaction saveTransaction(
            Account account,
            TransactionDirection direction,
            BigDecimal amount,
            String currency,
            String description
    ) {
        Transaction transaction = new Transaction();
        transaction.setAccount(account);
        transaction.setType(TransactionType.TRANSFER);
        transaction.setDirection(direction);
        transaction.setAmount(amount);
        transaction.setCurrency(currency);
        transaction.setStatus(TransactionStatus.SUCCESS);
        transaction.setReference(UUID.randomUUID());
        transaction.setDescription(description);

        return transactionRepository.save(transaction);
    }

    private Transfer saveTransfer(
            Account fromAccount,
            Account toAccount,
            BigDecimal amount,
            String currency,
            UUID reference
    ) {
        Transfer transfer = new Transfer();
        transfer.setFromAccount(fromAccount);
        transfer.setToAccount(toAccount);
        transfer.setAmount(amount);
        transfer.setCurrency(currency);
        transfer.setStatus(TransactionStatus.SUCCESS);
        transfer.setReference(reference);

        return transferRepository.save(transfer);
    }

    private void auditTransfer(User currentUser, Transfer transfer, Transaction debit, Transaction credit) {
        auditService.log(
                currentUser.getId(),
                "TRANSFER_CREATE",
                "TRANSFER",
                transfer.getId(),
                Map.of(
                        "fromAccountId", transfer.getFromAccount().getId(),
                        "toAccountId", transfer.getToAccount().getId(),
                        "amount", transfer.getAmount().toPlainString(),
                        "currency", transfer.getCurrency(),
                        "transferReference", transfer.getReference().toString(),
                        "debitTransactionId", debit.getId(),
                        "creditTransactionId", credit.getId()
                )
        );
    }

    private TransferResponse toResponse(Transfer transfer) {
        return new TransferResponse(
                transfer.getId(),
                transfer.getFromAccount().getId(),
                transfer.getToAccount().getId(),
                transfer.getAmount(),
                transfer.getCurrency(),
                transfer.getStatus(),
                transfer.getReference(),
                transfer.getCreatedAt()
        );
    }

    private record LockedAccounts(Account fromAccount, Account toAccount) {}
}
