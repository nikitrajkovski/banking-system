package finki.diplomska.BankingSystem.model.dto;

import finki.diplomska.BankingSystem.model.enums.TransactionDirection;
import finki.diplomska.BankingSystem.model.enums.TransactionStatus;
import finki.diplomska.BankingSystem.model.enums.TransactionType;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.UUID;

public record TransactionResponse(
        Long id,
        Long accountId,
        TransactionType type,
        TransactionDirection direction,
        BigDecimal amount,
        String currency,
        TransactionStatus status,
        UUID reference,
        String description,
        Instant createdAt
) {}
