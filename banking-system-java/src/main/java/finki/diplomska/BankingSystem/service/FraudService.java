package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.FraudCheck;
import finki.diplomska.BankingSystem.model.Transaction;
import finki.diplomska.BankingSystem.model.enums.FraudDecision;
import finki.diplomska.BankingSystem.repository.FraudCheckRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;

import java.math.BigDecimal;
import java.math.RoundingMode;
import java.util.Optional;

@Service
@RequiredArgsConstructor
public class FraudService {
    private static final BigDecimal MAX_RISK_SCORE = new BigDecimal("99.00");

    private final FraudCheckRepository fraudCheckRepository;

    @Value("${fraud.threshold:10000}")
    private BigDecimal threshold;

    public Optional<FraudCheck> reviewIfRequired(Transaction transaction) {
        if (transaction.getAmount().compareTo(threshold) <= 0) {
            return Optional.empty();
        }

        FraudCheck fraudCheck = new FraudCheck();
        fraudCheck.setTransaction(transaction);
        fraudCheck.setRiskScore(calculateRiskScore(transaction.getAmount()));
        fraudCheck.setDecision(resolveDecision(transaction.getAmount()));

        return Optional.of(fraudCheckRepository.save(fraudCheck));
    }

    private BigDecimal calculateRiskScore(BigDecimal amount) {
        BigDecimal score = amount
                .divide(threshold, 2, RoundingMode.HALF_UP)
                .multiply(new BigDecimal("10.00"));

        return score.min(MAX_RISK_SCORE).setScale(2, RoundingMode.HALF_UP);
    }

    private FraudDecision resolveDecision(BigDecimal amount) {
        if (amount.compareTo(threshold.multiply(new BigDecimal("10"))) >= 0) {
            return FraudDecision.REJECTED;
        }

        return FraudDecision.REVIEW;
    }
}
