package finki.diplomska.BankingSystem.model.dto;

import java.math.BigDecimal;

public record PurchaseRequest(
        Long accountId,
        Long merchantId,
        BigDecimal amount,
        String currency,
        String description
) {}
