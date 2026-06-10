package finki.diplomska.BankingSystem.repository;

import finki.diplomska.BankingSystem.model.Transaction;
import lombok.NonNull;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;

import java.time.Instant;
import java.util.Optional;
import java.util.UUID;

public interface TransactionRepository extends JpaRepository<@NonNull Transaction, @NonNull Long> {
    Optional<Transaction> findByReference(UUID reference);

    Page<Transaction> findByAccountIdOrderByCreatedAtDesc(Long accountId, Pageable pageable);

    Page<Transaction> findByAccountUserIdOrderByCreatedAtDesc(Long userId, Pageable pageable);

    Page<Transaction> findByAccountIdAndCreatedAtAfterOrderByCreatedAtDesc(
            Long accountId,
            Instant createdAt,
            Pageable pageable
    );
}
