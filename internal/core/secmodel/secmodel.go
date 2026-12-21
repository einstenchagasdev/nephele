// Package secmodel enforces Nephele's pure 0-I/O security invariants,
// including Primary User 0 inviolability and strict Android package allowlisting.
package secmodel

import (
	"fmt"
	"strings"

	"github.com/einstenchagasdev/nephele/internal/core/diag"
)

const (
	// PrimaryUserID is Android Primary User 0, which Nephele MUST NEVER mutate,
	// suspend, wipe, or delete.
	PrimaryUserID = 0

	// MaxPackageNameLen bounds Android package identifiers against parser DoS.
	MaxPackageNameLen = 255
)

// ValidateTargetUser enforces the Inviolable User-0 Law.
// Only strictly positive secondary/managed profile user IDs (> 0) are permitted.
func ValidateTargetUser(userID int) error {
	if userID == PrimaryUserID {
		return diag.Contract("err_user0_inviolable", "operations targeting Android primary user 0 are strictly forbidden")
	}
	if userID < 0 {
		return diag.Contract("err_invalid_user_id", fmt.Sprintf("target Android user ID must be > 0, got %d", userID))
	}
	return nil
}

// ValidatePackageName performs pure LangSec lexical validation of an Android
// applicationId/package name, preventing shell/ADB argument injection and traversal.
func ValidatePackageName(pkg string) error {
	if pkg == "" {
		return diag.Contract("err_invalid_package_name", "package name must not be empty")
	}
	if len(pkg) > MaxPackageNameLen {
		return diag.Contract("err_invalid_package_name", fmt.Sprintf("package name exceeds max length %d", MaxPackageNameLen))
	}
	if strings.HasPrefix(pkg, "-") {
		return diag.Contract("err_invalid_package_name", "package name must not start with '-'")
	}

	segments := strings.Split(pkg, ".")
	if len(segments) < 2 {
		return diag.Contract("err_invalid_package_name", "package name must contain at least two dot-separated segments")
	}

	for _, seg := range segments {
		if seg == "" {
			return diag.Contract("err_invalid_package_name", "package name must not contain empty segments or consecutive dots")
		}
		if !isASCIIAlpha(seg[0]) {
			return diag.Contract("err_invalid_package_name", "each package segment must begin with an ASCII letter")
		}
		for i := 1; i < len(seg); i++ {
			c := seg[i]
			if !isASCIIAlpha(c) && !isASCIIDigit(c) && c != '_' {
				return diag.Contract("err_invalid_package_name", fmt.Sprintf("package name contains forbidden character %q", c))
			}
		}
	}

	return nil
}

func isASCIIAlpha(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}
