package finki.diplomska.BankingSystem.repository;

import finki.diplomska.BankingSystem.model.Purchase;
import lombok.NonNull;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;

import java.util.Optional;
import java.util.UUID;

public interface PurchaseRepository extends JpaRepository<@NonNull Purchase, @NonNull Long> {
    Optional<Purchase> findByReference(UUID reference);

    Page<Purchase> findByAccountIdOrderByCreatedAtDesc(Long accountId, Pageable pageable);
}
