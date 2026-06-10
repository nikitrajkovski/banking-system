package finki.diplomska.BankingSystem.service;

import finki.diplomska.BankingSystem.model.User;
import finki.diplomska.BankingSystem.model.dto.UserResponse;
import finki.diplomska.BankingSystem.model.enums.Role;
import finki.diplomska.BankingSystem.model.enums.UserStatus;
import finki.diplomska.BankingSystem.model.exceptions.BadRequestException;
import finki.diplomska.BankingSystem.model.exceptions.ForbiddenException;
import finki.diplomska.BankingSystem.model.exceptions.NotFoundException;
import finki.diplomska.BankingSystem.repository.UserRepository;
import lombok.RequiredArgsConstructor;
import org.springframework.stereotype.Service;

@Service
@RequiredArgsConstructor
public class UserService {
    private final UserRepository userRepository;

    public UserResponse getUserProfile(Long id, User currentUser) {
        if (!currentUser.getId().equals(id) && currentUser.getRole() != Role.ADMIN) {
            throw new ForbiddenException("You can only view your own profile");
        }

        User user = userRepository.findById(id)
                .orElseThrow(() -> new NotFoundException("User not found"));

        return toResponse(user);
    }

    public UserResponse updateStatus(Long id, UserStatus status) {
        if (status == null) {
            throw new BadRequestException("User status is required");
        }

        User user = userRepository.findById(id)
                .orElseThrow(() -> new NotFoundException("User not found"));
        user.setStatus(status);

        return toResponse(userRepository.save(user));
    }

    public UserResponse toResponse(User user) {
        return new UserResponse(
                user.getId(),
                user.getFirstName(),
                user.getLastName(),
                user.getEmail(),
                user.getRole(),
                user.getStatus()
        );
    }
}
