package finki.diplomska.BankingSystem.repository;

import finki.diplomska.BankingSystem.model.Merchant;
import lombok.NonNull;
import org.springframework.data.jpa.repository.JpaRepository;

import java.util.List;

public interface MerchantRepository extends JpaRepository<@NonNull Merchant, @NonNull Long> {
    List<Merchant> findByStatus(String status);
}
