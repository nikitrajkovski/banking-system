package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Merchant;
import finki.diplomska.BankingSystem.model.dto.MerchantResponse;
import finki.diplomska.BankingSystem.model.exceptions.BadRequestException;
import finki.diplomska.BankingSystem.repository.MerchantRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.Locale;

@Service
@RequiredArgsConstructor
public class MerchantService {
    public static final String ACTIVE = "ACTIVE";

    private final MerchantRepository merchantRepository;

    public List<MerchantResponse> listMerchants() {
        return merchantRepository.findAll()
                .stream()
                .map(this::toResponse)
                .toList();
    }

    public MerchantResponse createMerchant(String name, String category, String status) {
        if (name == null || name.isBlank()) {
            throw new BadRequestException("Merchant name is required");
        }

        Merchant merchant = new Merchant();
        merchant.setName(name.trim());
        merchant.setCategory(category == null ? null : category.trim());
        merchant.setStatus(normalizeStatus(status));

        return toResponse(merchantRepository.save(merchant));
    }

    private String normalizeStatus(String status) {
        if (status == null || status.isBlank()) {
            return ACTIVE;
        }

        return status.trim().toUpperCase(Locale.ROOT);
    }

    private MerchantResponse toResponse(Merchant merchant) {
        return new MerchantResponse(
                merchant.getId(),
                merchant.getName(),
                merchant.getCategory(),
                merchant.getStatus(),
                merchant.getCreatedAt()
        );
    }
}
