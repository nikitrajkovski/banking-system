package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.Merchant;
import finki.diplomska.BankingSystem.model.Purchase;
import finki.diplomska.BankingSystem.model.Transaction;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.PurchaseResponse;
import finki.diplomska.BankingSystem.model.enums.AccountStatus;
import finki.diplomska.BankingSystem.model.enums.AccountType;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.TransactionStatus;
import finki.diplomska.BankingSystem.model.enums.UserStatus;
import finki.diplomska.BankingSystem.model.exceptions.BadRequestException;
import finki.diplomska.BankingSystem.repository.AccountRepository;
import finki.diplomska.BankingSystem.repository.MerchantRepository;
import finki.diplomska.BankingSystem.repository.PurchaseRepository;
import finki.diplomska.BankingSystem.repository.TransactionRepository;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.Optional;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class PurchaseServiceTest {

    @Mock
    private AccountRepository accountRepository;

    @Mock
    private MerchantRepository merchantRepository;

    @Mock
    private PurchaseRepository purchaseRepository;

    @Mock
    private TransactionRepository transactionRepository;

    @Mock
    private AuditService auditService;

    @Mock
    private FraudService fraudService;

    @InjectMocks
    private PurchaseService purchaseService;

    @Test
    void purchaseDeductsBalanceAndCreatesRecords() {
        User owner = user(1L);
        Account account = account(10L, owner, new BigDecimal("100.00"));
        Merchant merchant = merchant(5L, MerchantService.ACTIVE);

        when(accountRepository.findByIdForUpdate(10L)).thenReturn(Optional.of(account));
        when(merchantRepository.findById(5L)).thenReturn(Optional.of(merchant));
        when(purchaseRepository.save(any(Purchase.class))).thenAnswer(invocation -> {
            Purchase purchase = invocation.getArgument(0);
            purchase.setId(50L);
            purchase.setCreatedAt(Instant.now());
            return purchase;
        });
        when(transactionRepository.save(any(Transaction.class))).thenAnswer(invocation -> {
            Transaction transaction = invocation.getArgument(0);
            transaction.setId(100L);
            transaction.setCreatedAt(Instant.now());
            return transaction;
        });
        when(fraudService.reviewIfRequired(any(Transaction.class))).thenReturn(Optional.empty());

        PurchaseResponse response = purchaseService.purchase(
                10L,
                5L,
                new BigDecimal("35.00"),
                "MKD",
                "Groceries",
                owner
        );

        assertThat(account.getBalance()).isEqualByComparingTo(new BigDecimal("65.00"));
        assertThat(response.id()).isEqualTo(50L);
        assertThat(response.status()).isEqualTo(TransactionStatus.SUCCESS);
        verify(auditService).log(eq(1L), eq("PURCHASE_CREATE"), eq("PURCHASE"), eq(50L), any());
    }

    @Test
    void purchaseRejectsInactiveMerchant() {
        User owner = user(1L);
        Account account = account(10L, owner, new BigDecimal("100.00"));
        when(accountRepository.findByIdForUpdate(10L)).thenReturn(Optional.of(account));
        when(merchantRepository.findById(5L)).thenReturn(Optional.of(merchant(5L, "INACTIVE")));

        assertThatThrownBy(() -> purchaseService.purchase(
                10L,
                5L,
                BigDecimal.TEN,
                "MKD",
                "Blocked merchant",
                owner
        )).isInstanceOf(BadRequestException.class);
    }

    private User user(Long id) {
        User user = new User();
        user.setId(id);
        user.setFirstName("User");
        user.setLastName(id.toString());
        user.setEmail("user" + id + "@example.com");
        user.setPasswordHash("hash");
        user.setRole(Role.CUSTOMER);
        user.setStatus(UserStatus.ACTIVE);
        return user;
    }

    private Account account(Long id, User owner, BigDecimal balance) {
        Account account = new Account();
        account.setId(id);
        account.setUser(owner);
        account.setAccountNumber("ACC" + id);
        account.setAccountType(AccountType.CHECKING);
        account.setBalance(balance);
        account.setCurrency("MKD");
        account.setStatus(AccountStatus.ACTIVE);
        account.setVersion(0L);
        return account;
    }

    private Merchant merchant(Long id, String status) {
        Merchant merchant = new Merchant();
        merchant.setId(id);
        merchant.setName("Merchant " + id);
        merchant.setCategory("Retail");
        merchant.setStatus(status);
        return merchant;
    }
}
