package finki.diplomska.BankingSystem.repository;

import finki.diplomska.BankingSystem.model.Transfer;
import lombok.NonNull;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.Pageable;
import org.springframework.data.jpa.repository.JpaRepository;

import java.util.Optional;
import java.util.UUID;

public interface TransferRepository extends JpaRepository<@NonNull Transfer, @NonNull Long> {
    Optional<Transfer> findByReference(UUID reference);

    Page<Transfer> findByFromAccountIdOrToAccountId(
            Long fromAccountId,
            Long toAccountId,
            Pageable pageable
    );
}
