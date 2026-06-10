package finki.diplomska.BankingSystem.model.dto;

import java.time.Instant;

public record MerchantResponse(
        Long id,
        String name,
        String category,
        String status,
        Instant createdAt
) {}
