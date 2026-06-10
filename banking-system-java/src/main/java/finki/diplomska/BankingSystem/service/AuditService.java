package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.AuditLog;
import finki.diplomska.BankingSystem.repository.AuditLogRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

import java.util.Map;

@Service
@RequiredArgsConstructor
public class AuditService {
    private final AuditLogRepository auditLogRepository;

    public AuditLog log(
            Long userId,
            String action,
            String entityType,
            Long entityId,
            Map<String, Object> metadata
    ) {
        AuditLog auditLog = new AuditLog();
        auditLog.setUserId(userId);
        auditLog.setAction(action);
        auditLog.setEntityType(entityType);
        auditLog.setEntityId(entityId);
        auditLog.setMetadata(metadata);
        return auditLogRepository.save(auditLog);
    }
}
