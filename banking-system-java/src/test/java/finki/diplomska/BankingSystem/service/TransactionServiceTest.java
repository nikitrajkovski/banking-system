package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.Transaction;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.TransactionResponse;
import finki.diplomska.BankingSystem.model.enums.AccountStatus;
import finki.diplomska.BankingSystem.model.enums.AccountType;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.TransactionDirection;
import finki.diplomska.BankingSystem.model.enums.TransactionStatus;
import finki.diplomska.BankingSystem.model.enums.TransactionType;
import finki.diplomska.BankingSystem.model.enums.UserStatus;
import finki.diplomska.BankingSystem.model.exceptions.BadRequestException;
import finki.diplomska.BankingSystem.repository.AccountRepository;
import finki.diplomska.BankingSystem.repository.TransactionRepository;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.data.domain.Page;
import org.springframework.data.domain.PageImpl;
import org.springframework.data.domain.Pageable;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.List;
import java.util.Optional;
import java.util.UUID;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class TransactionServiceTest {

    @Mock
    private AccountRepository accountRepository;

    @Mock
    private TransactionRepository transactionRepository;

    @Mock
    private AuditService auditService;

    @Mock
    private FraudService fraudService;

    @InjectMocks
    private TransactionService transactionService;

    @Test
    void depositIncreasesBalanceAndCreatesCreditTransaction() {
        User owner = user(1L, Role.CUSTOMER);
        Account account = account(10L, owner, new BigDecimal("100.00"));

        when(accountRepository.findByIdForUpdate(10L)).thenReturn(Optional.of(account));
        when(transactionRepository.save(any(Transaction.class))).thenAnswer(invocation -> {
            Transaction transaction = invocation.getArgument(0);
            transaction.setId(100L);
            transaction.setCreatedAt(Instant.now());
            return transaction;
        });
        when(fraudService.reviewIfRequired(any(Transaction.class))).thenReturn(Optional.empty());

        TransactionResponse response = transactionService.deposit(
                10L,
                new BigDecimal("50.00"),
                "MKD",
                "Cash deposit",
                owner
        );

        assertThat(account.getBalance()).isEqualByComparingTo(new BigDecimal("150.00"));
        assertThat(response.type()).isEqualTo(TransactionType.DEPOSIT);
        assertThat(response.direction()).isEqualTo(TransactionDirection.CREDIT);
        verify(auditService).log(eq(1L), eq("TRANSACTION_DEPOSIT"), eq("TRANSACTION"), eq(100L), any());
    }

    @Test
    void withdrawRejectsInsufficientFunds() {
        User owner = user(1L, Role.CUSTOMER);
        Account account = account(10L, owner, new BigDecimal("20.00"));
        when(accountRepository.findByIdForUpdate(10L)).thenReturn(Optional.of(account));

        assertThatThrownBy(() -> transactionService.withdraw(
                10L,
                new BigDecimal("50.00"),
                "MKD",
                "ATM withdrawal",
                owner
        )).isInstanceOf(BadRequestException.class);
    }

    @Test
    void listTransactionsUsesCurrentCustomerHistoryWhenNoAccountFilter() {
        User owner = user(1L, Role.CUSTOMER);
        Account account = account(10L, owner, new BigDecimal("100.00"));
        Transaction transaction = transaction(100L, account, TransactionType.DEPOSIT);

        when(transactionRepository.findByAccountUserIdOrderByCreatedAtDesc(
                eq(1L),
                any(Pageable.class)
        )).thenReturn(new PageImpl<>(List.of(transaction)));

        Page<TransactionResponse> response = transactionService.listTransactions(null, 0, 20, owner);

        assertThat(response.getContent()).hasSize(1);
        assertThat(response.getContent().getFirst().id()).isEqualTo(100L);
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

    private Account account(Long id, User owner, BigDecimal balance) {
        Account account = new Account();
        account.setId(id);
        account.setUser(owner);
        account.setAccountNumber("ACC123");
        account.setAccountType(AccountType.CHECKING);
        account.setBalance(balance);
        account.setCurrency("MKD");
        account.setStatus(AccountStatus.ACTIVE);
        account.setVersion(0L);
        return account;
    }

    private Transaction transaction(Long id, Account account, TransactionType type) {
        Transaction transaction = new Transaction();
        transaction.setId(id);
        transaction.setAccount(account);
        transaction.setType(type);
        transaction.setDirection(TransactionDirection.CREDIT);
        transaction.setAmount(BigDecimal.TEN);
        transaction.setCurrency("MKD");
        transaction.setStatus(TransactionStatus.SUCCESS);
        transaction.setReference(UUID.randomUUID());
        transaction.setCreatedAt(Instant.now());
        return transaction;
    }
}
