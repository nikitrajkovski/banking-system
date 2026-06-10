package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.Transaction;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.AccountResponse;
import finki.diplomska.BankingSystem.model.dto.TransactionResponse;
import finki.diplomska.BankingSystem.model.enums.AccountStatus;
import finki.diplomska.BankingSystem.model.enums.AccountType;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.TransactionDirection;
import finki.diplomska.BankingSystem.model.enums.TransactionStatus;
import finki.diplomska.BankingSystem.model.enums.TransactionType;
import finki.diplomska.BankingSystem.model.enums.UserStatus;
import finki.diplomska.BankingSystem.model.exceptions.ForbiddenException;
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
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class AccountServiceTest {

    @Mock
    private AccountRepository accountRepository;

    @Mock
    private TransactionRepository transactionRepository;

    @InjectMocks
    private AccountService accountService;

    @Test
    void openAccountCreatesActiveAccountWithDefaultCurrency() {
        User currentUser = user(1L, Role.CUSTOMER);
        when(accountRepository.existsByAccountNumber(any())).thenReturn(false);
        when(accountRepository.save(any(Account.class))).thenAnswer(invocation -> {
            Account account = invocation.getArgument(0);
            account.setId(10L);
            account.setVersion(0L);
            return account;
        });

        AccountResponse response = accountService.openAccount(AccountType.CHECKING, null, currentUser);

        assertThat(response.id()).isEqualTo(10L);
        assertThat(response.userId()).isEqualTo(1L);
        assertThat(response.currency()).isEqualTo("MKD");
        assertThat(response.status()).isEqualTo(AccountStatus.ACTIVE);
        assertThat(response.balance()).isEqualByComparingTo(BigDecimal.ZERO);
    }

    @Test
    void getAccountRejectsDifferentCustomer() {
        User owner = user(1L, Role.CUSTOMER);
        User other = user(2L, Role.CUSTOMER);
        when(accountRepository.findById(10L)).thenReturn(Optional.of(account(10L, owner)));

        assertThatThrownBy(() -> accountService.getAccount(10L, other))
                .isInstanceOf(ForbiddenException.class);
    }

    @Test
    void getStatementMapsRecentTransactions() {
        User owner = user(1L, Role.CUSTOMER);
        Account account = account(10L, owner);
        Transaction transaction = transaction(100L, account);

        when(accountRepository.findById(10L)).thenReturn(Optional.of(account));
        when(transactionRepository.findByAccountIdAndCreatedAtAfterOrderByCreatedAtDesc(
                eq(10L),
                any(Instant.class),
                any(Pageable.class)
        )).thenReturn(new PageImpl<>(List.of(transaction)));

        Page<TransactionResponse> statement = accountService.getStatement(10L, 0, 20, owner);

        assertThat(statement.getContent()).hasSize(1);
        assertThat(statement.getContent().getFirst().id()).isEqualTo(100L);
        assertThat(statement.getContent().getFirst().type()).isEqualTo(TransactionType.DEPOSIT);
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
        account.setAccountNumber("ACC123");
        account.setAccountType(AccountType.CHECKING);
        account.setBalance(BigDecimal.TEN);
        account.setCurrency("MKD");
        account.setStatus(AccountStatus.ACTIVE);
        account.setVersion(0L);
        return account;
    }

    private Transaction transaction(Long id, Account account) {
        Transaction transaction = new Transaction();
        transaction.setId(id);
        transaction.setAccount(account);
        transaction.setType(TransactionType.DEPOSIT);
        transaction.setDirection(TransactionDirection.CREDIT);
        transaction.setAmount(BigDecimal.TEN);
        transaction.setCurrency("MKD");
        transaction.setStatus(TransactionStatus.SUCCESS);
        transaction.setReference(UUID.randomUUID());
        transaction.setDescription("Deposit");
        transaction.setCreatedAt(Instant.now());
        return transaction;
    }
}
