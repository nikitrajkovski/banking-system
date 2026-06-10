package finki.diplomska.BankingSystem.model.dto;

public record AdminStatsResponse(
        long users,
        long accounts,
        long transactions,
        long transfers,
        long merchants,
        long purchases,
        long fraudChecks,
        long auditLogs
) {}
