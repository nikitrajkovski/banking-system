package finki.diplomska.BankingSystem.model.dto;

import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.UserStatus;

public record UserResponse(
        Long id,
        String firstName,
        String lastName,
        String email,
        Role role,
        UserStatus status
) {}