package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.UserResponse;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.UserStatus;
import finki.diplomska.BankingSystem.model.exceptions.ForbiddenException;
import finki.diplomska.BankingSystem.repository.UserRepository;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.InjectMocks;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;

import java.util.Optional;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;

@ExtendWith(MockitoExtension.class)
class UserServiceTest {

    @Mock
    private UserRepository userRepository;

    @InjectMocks
    private UserService userService;

    @Test
    void getUserProfileAllowsSameUser() {
        User user = user(1L, Role.CUSTOMER, UserStatus.ACTIVE);
        when(userRepository.findById(1L)).thenReturn(Optional.of(user));

        UserResponse response = userService.getUserProfile(1L, user);

        assertThat(response.id()).isEqualTo(1L);
        assertThat(response.email()).isEqualTo("user1@example.com");
    }

    @Test
    void getUserProfileRejectsDifferentCustomer() {
        User currentUser = user(1L, Role.CUSTOMER, UserStatus.ACTIVE);

        assertThatThrownBy(() -> userService.getUserProfile(2L, currentUser))
                .isInstanceOf(ForbiddenException.class);
    }

    @Test
    void updateStatusPersistsNewStatus() {
        User user = user(1L, Role.CUSTOMER, UserStatus.ACTIVE);
        when(userRepository.findById(1L)).thenReturn(Optional.of(user));
        when(userRepository.save(user)).thenReturn(user);

        UserResponse response = userService.updateStatus(1L, UserStatus.BLOCKED);

        assertThat(response.status()).isEqualTo(UserStatus.BLOCKED);
        verify(userRepository).save(user);
    }

    private User user(Long id, Role role, UserStatus status) {
        User user = new User();
        user.setId(id);
        user.setFirstName("User");
        user.setLastName(id.toString());
        user.setEmail("user" + id + "@example.com");
        user.setPasswordHash("hash");
        user.setRole(role);
        user.setStatus(status);
        return user;
    }
}
