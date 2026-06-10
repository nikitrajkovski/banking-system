package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.AuditLog;
import finki.diplomska.BankingSystem.model.dto.AuditLogResponse;
import finki.diplomska.BankingSystem.repository.AuditLogRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageRequest;
import org.springframework.data.domain.Sort;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class AuditLogService {
    private static final int MAX_PAGE_SIZE = 100;

    private final AuditLogRepository auditLogRepository;

    public Page<AuditLogResponse> listAuditLogs(
            Long userId,
            String entityType,
            Long entityId,
            int page,
            int size
    ) {
        PageRequest pageRequest = PageRequest.of(
                normalizePage(page),
                normalizeSize(size),
                Sort.by(Sort.Direction.DESC, "createdAt")
        );

        if (userId != null) {
            return auditLogRepository.findByUserId(userId, pageRequest).map(this::toResponse);
        }

        if (entityType != null && entityId != null) {
            return auditLogRepository
                    .findByEntityTypeAndEntityId(entityType, entityId, pageRequest)
                    .map(this::toResponse);
        }

        return auditLogRepository.findAll(pageRequest).map(this::toResponse);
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

    private AuditLogResponse toResponse(AuditLog auditLog) {
        return new AuditLogResponse(
                auditLog.getId(),
                auditLog.getUserId(),
                auditLog.getAction(),
                auditLog.getEntityType(),
                auditLog.getEntityId(),
                auditLog.getMetadata(),
                auditLog.getCreatedAt()
        );
    }
}
