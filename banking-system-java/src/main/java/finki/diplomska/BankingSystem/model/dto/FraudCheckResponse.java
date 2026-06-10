package finki.diplomska.BankingSystem.model.dto;

import finki.diplomska.BankingSystem.model.enums.FraudDecision;

import java.math.BigDecimal;
import java.time.Instant;

public record FraudCheckResponse(
        Long id,
        Long transactionId,
        BigDecimal riskScore,
        FraudDecision decision,
        Instant createdAt
) {}
