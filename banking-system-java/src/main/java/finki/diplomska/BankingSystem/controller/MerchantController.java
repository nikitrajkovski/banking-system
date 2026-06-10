package finki.diplomska.BankingSystem.controller;

import finki.diplomska.BankingSystem.model.dto.MerchantRequest;
import finki.diplomska.BankingSystem.model.dto.MerchantResponse;
import finki.diplomska.BankingSystem.service.MerchantService;
import lombok.RequiredArgsConstructor;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

@RestController
@RequestMapping("/api/v1/merchants")
@RequiredArgsConstructor
public class MerchantController {
    private final MerchantService merchantService;

    @GetMapping
    public ResponseEntity<List<MerchantResponse>> listMerchants() {
        return ResponseEntity.ok(merchantService.listMerchants());
    }

    @PostMapping
    public ResponseEntity<MerchantResponse> createMerchant(@RequestBody MerchantRequest request) {
        return ResponseEntity.ok(merchantService.createMerchant(
                request.name(),
                request.category(),
                request.status()
        ));
    }
}
