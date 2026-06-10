package finki.diplomska.BankingSystem.model.dto;

import finki.diplomska.BankingSystem.model.enums.UserStatus;

public record UpdateUserStatusRequest(UserStatus status) {}
