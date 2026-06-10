package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.Merchant;
import finki.diplomska.BankingSystem.model.Purchase;
import finki.diplomska.BankingSystem.model.Transaction;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.PurchaseResponse;
import finki.diplomska.BankingSystem.model.enums.AccountStatus;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.TransactionDirection;
import finki.diplomska.BankingSystem.model.enums.TransactionStatus;
import finki.diplomska.BankingSystem.model.enums.TransactionType;
import finki.diplomska.BankingSystem.model.exceptions.BadRequestException;
import finki.diplomska.BankingSystem.model.exceptions.ForbiddenException;
import finki.diplomska.BankingSystem.model.exceptions.NotFoundException;
import finki.diplomska.BankingSystem.repository.AccountRepository;
import finki.diplomska.BankingSystem.repository.MerchantRepository;
import finki.diplomska.BankingSystem.repository.PurchaseRepository;
import finki.diplomska.BankingSystem.repository.TransactionRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;
import org.springframework.transaction.annotation.Transactional;

import java.math.BigDecimal;
import java.util.Locale;
import java.util.Map;
import java.util.UUID;

@Service
@RequiredArgsConstructor
public class PurchaseService {
    private final AccountRepository accountRepository;
    private final MerchantRepository merchantRepository;
    private final PurchaseRepository purchaseRepository;
    private final TransactionRepository transactionRepository;
    private final AuditService auditService;
    private final FraudService fraudService;

    @Transactional
    public PurchaseResponse purchase(
            Long accountId,
            Long merchantId,
            BigDecimal amount,
            String currency,
            String description,
            User currentUser
    ) {
        Account account = getLockedAuthorizedAccount(accountId, currentUser);
        Merchant merchant = getActiveMerchant(merchantId);
        BigDecimal normalizedAmount = validateAmount(amount);
        String normalizedCurrency = normalizeCurrency(currency, account);

        if (account.getBalance().compareTo(normalizedAmount) < 0) {
            throw new BadRequestException("Insufficient funds");
        }

        account.setBalance(account.getBalance().subtract(normalizedAmount));

        UUID reference = UUID.randomUUID();
        Purchase purchase = savePurchase(account, merchant, normalizedAmount, normalizedCurrency, reference);
        Transaction transaction = saveTransaction(account, normalizedAmount, normalizedCurrency, description);

        auditPurchase(currentUser, purchase, transaction);
        fraudService.reviewIfRequired(transaction);

        return toResponse(purchase);
    }

    private Account getLockedAuthorizedAccount(Long accountId, User currentUser) {
        if (accountId == null) {
            throw new BadRequestException("Account id is required");
        }

        Account account = accountRepository.findByIdForUpdate(accountId)
                .orElseThrow(() -> new NotFoundException("Account not found"));

        if (!account.getUser().getId().equals(currentUser.getId()) && currentUser.getRole() != Role.ADMIN) {
            throw new ForbiddenException("You can only purchase from your own account");
        }

        if (account.getStatus() != AccountStatus.ACTIVE) {
            throw new BadRequestException("Account is not active");
        }

        return account;
    }

    private Merchant getActiveMerchant(Long merchantId) {
        if (merchantId == null) {
            throw new BadRequestException("Merchant id is required");
        }

        Merchant merchant = merchantRepository.findById(merchantId)
                .orElseThrow(() -> new NotFoundException("Merchant not found"));

        if (!MerchantService.ACTIVE.equalsIgnoreCase(merchant.getStatus())) {
            throw new BadRequestException("Merchant is not active");
        }

        return merchant;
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

    private Purchase savePurchase(
            Account account,
            Merchant merchant,
            BigDecimal amount,
            String currency,
            UUID reference
    ) {
        Purchase purchase = new Purchase();
        purchase.setAccount(account);
        purchase.setMerchant(merchant);
        purchase.setAmount(amount);
        purchase.setCurrency(currency);
        purchase.setStatus(TransactionStatus.SUCCESS);
        purchase.setReference(reference);

        return purchaseRepository.save(purchase);
    }

    private Transaction saveTransaction(
            Account account,
            BigDecimal amount,
            String currency,
            String description
    ) {
        Transaction transaction = new Transaction();
        transaction.setAccount(account);
        transaction.setType(TransactionType.PURCHASE);
        transaction.setDirection(TransactionDirection.DEBIT);
        transaction.setAmount(amount);
        transaction.setCurrency(currency);
        transaction.setStatus(TransactionStatus.SUCCESS);
        transaction.setReference(UUID.randomUUID());
        transaction.setDescription(description);

        return transactionRepository.save(transaction);
    }

    private void auditPurchase(User currentUser, Purchase purchase, Transaction transaction) {
        auditService.log(
                currentUser.getId(),
                "PURCHASE_CREATE",
                "PURCHASE",
                purchase.getId(),
                Map.of(
                        "accountId", purchase.getAccount().getId(),
                        "merchantId", purchase.getMerchant().getId(),
                        "amount", purchase.getAmount().toPlainString(),
                        "currency", purchase.getCurrency(),
                        "purchaseReference", purchase.getReference().toString(),
                        "transactionId", transaction.getId()
                )
        );
    }

    private PurchaseResponse toResponse(Purchase purchase) {
        return new PurchaseResponse(
                purchase.getId(),
                purchase.getAccount().getId(),
                purchase.getMerchant().getId(),
                purchase.getAmount(),
                purchase.getCurrency(),
                purchase.getStatus(),
                purchase.getReference(),
                purchase.getCreatedAt()
        );
    }
}
