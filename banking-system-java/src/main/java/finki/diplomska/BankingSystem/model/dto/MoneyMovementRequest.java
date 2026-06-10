package finki.diplomska.BankingSystem.model.dto;

import java.math.BigDecimal;

public record MoneyMovementRequest(
        Long accountId,
        BigDecimal amount,
        String currency,
        String description
) {}
