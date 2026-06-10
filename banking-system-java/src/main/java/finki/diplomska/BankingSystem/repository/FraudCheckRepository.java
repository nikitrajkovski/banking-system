package finki.diplomska.BankingSystem.repository;

import finki.diplomska.BankingSystem.model.FraudCheck;
import finki.diplomska.BankingSystem.model.enums.FraudDecision;
import lombok.NonNull;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;

public interface FraudCheckRepository extends JpaRepository<@NonNull FraudCheck, @NonNull Long> {
    Page<FraudCheck> findByDecision(FraudDecision decision, Pageable pageable);
}
