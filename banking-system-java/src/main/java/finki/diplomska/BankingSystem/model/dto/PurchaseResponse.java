package finki.diplomska.BankingSystem.model.dto;

import finki.diplomska.BankingSystem.model.enums.TransactionStatus;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.UUID;

public record PurchaseResponse(
        Long id,
        Long accountId,
        Long merchantId,
        BigDecimal amount,
        String currency,
        TransactionStatus status,
        UUID reference,
        Instant createdAt
) {}
