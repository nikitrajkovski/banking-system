package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.FraudCheck;
import finki.diplomska.BankingSystem.model.dto.FraudCheckResponse;
import finki.diplomska.BankingSystem.model.enums.FraudDecision;
import finki.diplomska.BankingSystem.repository.FraudCheckRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Sort;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class FraudReviewService {
    private static final int MAX_PAGE_SIZE = 100;

    private final FraudCheckRepository fraudCheckRepository;

    public Page<FraudCheckResponse> listFraudChecks(FraudDecision decision, int page, int size) {
        PageRequest pageRequest = PageRequest.of(
                normalizePage(page),
                normalizeSize(size),
                Sort.by(Sort.Direction.DESC, "createdAt")
        );

        Page<FraudCheck> fraudChecks = decision == null
                ? fraudCheckRepository.findAll(pageRequest)
                : fraudCheckRepository.findByDecision(decision, pageRequest);

        return fraudChecks.map(this::toResponse);
    }

    private int normalizePage(int page) {
        return Math.max(page, 0);
    }

    private int normalizeSize(int size) {
        if (size < 1) {
            return 20;
        }
        return Math.min(size, MAX_PAGE_SIZE);
    }

    private FraudCheckResponse toResponse(FraudCheck fraudCheck) {
        return new FraudCheckResponse(
                fraudCheck.getId(),
                fraudCheck.getTransaction().getId(),
                fraudCheck.getRiskScore(),
                fraudCheck.getDecision(),
                fraudCheck.getCreatedAt()
        );
    }
}
