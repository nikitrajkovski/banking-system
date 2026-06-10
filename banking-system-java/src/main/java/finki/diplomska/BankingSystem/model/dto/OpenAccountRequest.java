package finki.diplomska.BankingSystem.model.dto;

import finki.diplomska.BankingSystem.model.enums.AccountType;

public record OpenAccountRequest(AccountType accountType, String currency) {}
