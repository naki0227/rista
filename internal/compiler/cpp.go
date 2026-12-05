package compiler

import "fmt"

// GenerateCPP emits a standalone C++ program for p.
func GenerateCPP(p Program) string {
	return fmt.Sprintf(`#include <cstdint>
#include <iostream>

int main() {
    constexpr std::int64_t left = %dLL;
    constexpr std::int64_t right = %dLL;
    std::cout << (left - right) << '\n';
    return 0;
}
`, p.left, p.right)
}
