package finki.diplomska.BankingSystem.model.dto;

import java.math.BigDecimal;

public record BalanceResponse(Long accountId, BigDecimal balance, String currency) {}
