package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.Account;
import finki.diplomska.BankingSystem.model.Transaction;
import finki.diplomska.BankingSystem.model.Transfer;
import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.TransferResponse;
import finki.diplomska.BankingSystem.model.enums.AccountStatus;
import finki.diplomska.BankingSystem.model.enums.AccountType;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.TransactionStatus;
import finki.diplomska.BankingSystem.model.enums.UserStatus;
import finki.diplomska.BankingSystem.model.exceptions.BadRequestException;
import finki.diplomska.BankingSystem.repository.AccountRepository;
import finki.diplomska.BankingSystem.repository.TransactionRepository;
import finki.diplomska.BankingSystem.repository.TransferRepository;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InOrder;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.math.BigDecimal;
import java.time.Instant;
import java.util.Optional;
import java.util.concurrent.atomic.AtomicLong;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.Mockito.inOrder;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class TransferServiceTest {

    @Mock
    private AccountRepository accountRepository;

    @Mock
    private TransactionRepository transactionRepository;

    @Mock
    private TransferRepository transferRepository;

    @Mock
    private AuditService auditService;

    @Mock
    private FraudService fraudService;

    @InjectMocks
    private TransferService transferService;

    @Test
    void transferMovesBalanceAndCreatesRecords() {
        User owner = user(1L);
        Account from = account(10L, owner, new BigDecimal("100.00"));
        Account to = account(20L, user(2L), new BigDecimal("25.00"));
        AtomicLong transactionIds = new AtomicLong(100L);

        when(accountRepository.findByIdForUpdate(10L)).thenReturn(Optional.of(from));
        when(accountRepository.findByIdForUpdate(20L)).thenReturn(Optional.of(to));
        when(transactionRepository.save(any(Transaction.class))).thenAnswer(invocation -> {
            Transaction transaction = invocation.getArgument(0);
            transaction.setId(transactionIds.getAndIncrement());
            transaction.setCreatedAt(Instant.now());
            return transaction;
        });
        when(transferRepository.save(any(Transfer.class))).thenAnswer(invocation -> {
            Transfer transfer = invocation.getArgument(0);
            transfer.setId(50L);
            transfer.setCreatedAt(Instant.now());
            return transfer;
        });
        when(fraudService.reviewIfRequired(any(Transaction.class))).thenReturn(Optional.empty());

        TransferResponse response = transferService.transfer(
                10L,
                20L,
                new BigDecimal("40.00"),
                "MKD",
                "Rent",
                owner
        );

        assertThat(from.getBalance()).isEqualByComparingTo(new BigDecimal("60.00"));
        assertThat(to.getBalance()).isEqualByComparingTo(new BigDecimal("65.00"));
        assertThat(response.id()).isEqualTo(50L);
        assertThat(response.status()).isEqualTo(TransactionStatus.SUCCESS);
        verify(auditService).log(eq(1L), eq("TRANSFER_CREATE"), eq("TRANSFER"), eq(50L), any());

        InOrder lockOrder = inOrder(accountRepository);
        lockOrder.verify(accountRepository).findByIdForUpdate(10L);
        lockOrder.verify(accountRepository).findByIdForUpdate(20L);
    }

    @Test
    void transferRejectsSameAccount() {
        User owner = user(1L);

        assertThatThrownBy(() -> transferService.transfer(
                10L,
                10L,
                BigDecimal.TEN,
                "MKD",
                "Self transfer",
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
}
