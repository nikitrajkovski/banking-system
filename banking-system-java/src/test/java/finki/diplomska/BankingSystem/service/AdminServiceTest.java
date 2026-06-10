package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.AccountResponse;
import finki.diplomska.BankingSystem.model.dto.AdminStatsResponse;
import finki.diplomska.BankingSystem.model.enums.AccountStatus;
import finki.diplomska.BankingSystem.model.enums.AccountType;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.UserStatus;
import finki.diplomska.BankingSystem.repository.AccountRepository;
import finki.diplomska.BankingSystem.repository.AuditLogRepository;
import finki.diplomska.BankingSystem.repository.FraudCheckRepository;
import finki.diplomska.BankingSystem.repository.MerchantRepository;
import finki.diplomska.BankingSystem.repository.PurchaseRepository;
import finki.diplomska.BankingSystem.repository.TransactionRepository;
import finki.diplomska.BankingSystem.repository.TransferRepository;
import finki.diplomska.BankingSystem.repository.UserRepository;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.math.BigDecimal;
import java.util.Optional;

import static org.assertj.core.api.Assertions.assertThat;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class AdminServiceTest {

    @Mock
    private UserRepository userRepository;

    @Mock
    private AccountRepository accountRepository;

    @Mock
    private TransactionRepository transactionRepository;

    @Mock
    private TransferRepository transferRepository;

    @Mock
    private MerchantRepository merchantRepository;

    @Mock
    private PurchaseRepository purchaseRepository;

    @Mock
    private FraudCheckRepository fraudCheckRepository;

    @Mock
    private AuditLogRepository auditLogRepository;

    @Mock
    private AuditService auditService;

    @InjectMocks
    private AdminService adminService;

    @Test
    void freezeAccountUpdatesStatusAndWritesAuditLog() {
        User admin = user(1L, Role.ADMIN);
        Account account = account(10L, user(2L, Role.CUSTOMER));
        when(accountRepository.findById(10L)).thenReturn(Optional.of(account));
        when(accountRepository.save(account)).thenReturn(account);

        AccountResponse response = adminService.freezeAccount(10L, admin);

        assertThat(response.status()).isEqualTo(AccountStatus.FROZEN);
        verify(auditService).log(eq(1L), eq("ACCOUNT_FREEZE"), eq("ACCOUNT"), eq(10L), any());
    }

    @Test
    void getStatsReturnsRepositoryCounts() {
        when(userRepository.count()).thenReturn(1L);
        when(accountRepository.count()).thenReturn(2L);
        when(transactionRepository.count()).thenReturn(3L);
        when(transferRepository.count()).thenReturn(4L);
        when(merchantRepository.count()).thenReturn(5L);
        when(purchaseRepository.count()).thenReturn(6L);
        when(fraudCheckRepository.count()).thenReturn(7L);
        when(auditLogRepository.count()).thenReturn(8L);

        AdminStatsResponse response = adminService.getStats();

        assertThat(response.users()).isEqualTo(1L);
        assertThat(response.accounts()).isEqualTo(2L);
        assertThat(response.transactions()).isEqualTo(3L);
        assertThat(response.auditLogs()).isEqualTo(8L);
    }

    private User user(Long id, Role role) {
        User user = new User();
        user.setId(id);
        user.setFirstName("User");
        user.setLastName(id.toString());
        user.setEmail("user" + id + "@example.com");
        user.setPasswordHash("hash");
        user.setRole(role);
        user.setStatus(UserStatus.ACTIVE);
        return user;
    }

    private Account account(Long id, User owner) {
        Account account = new Account();
        account.setId(id);
        account.setUser(owner);
        account.setAccountNumber("ACC" + id);
        account.setAccountType(AccountType.CHECKING);
        account.setBalance(BigDecimal.TEN);
        account.setCurrency("MKD");
        account.setStatus(AccountStatus.ACTIVE);
        account.setVersion(0L);
        return account;
    }
}
