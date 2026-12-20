/// The optional monetary caps shared by creating a key and approving an app.
/// Only a deliberately blank field means that the corresponding cap is absent.
class KeyMoneyLimits {
  const KeyMoneyLimits._({this.budget, this.maxPrice});

  final double? budget;
  final double? maxPrice;

  // These shapes may mean either a decimal or a thousands-grouped integer.
  // Blank is the only way to remove a cap; don't guess what amount was intended.
  static final _ambiguousGroup = RegExp(r'^\+?[1-9][0-9]{0,2}[,.][0-9]{3}$');

  // Values already saved as numbers are unambiguous. Display an existing
  // three-place decimal with a trailing zero so submitting it unchanged works.
  static String inputText(double? amount) {
    final text = amount?.toString() ?? '';
    return _ambiguousGroup.hasMatch(text) ? '${text}0' : text;
  }

  static KeyMoneyLimits parse({required bool paid, required String budget, required String maxPrice}) {
    if (!paid) return const KeyMoneyLimits._();
    return KeyMoneyLimits._(budget: _amount(budget, KeyMoneyField.budget), maxPrice: _amount(maxPrice, KeyMoneyField.maxPrice));
  }

  static double? _amount(String raw, KeyMoneyField field) {
    final text = raw.trim();
    if (text.isEmpty) return null;
    final amount = double.tryParse(text.replaceAll(',', '.'));
    if (amount == null || !amount.isFinite || amount < 0 || _ambiguousGroup.hasMatch(text)) {
      throw InvalidKeyMoneyLimit(field);
    }
    return amount;
  }
}

enum KeyMoneyField { budget, maxPrice }

class InvalidKeyMoneyLimit implements Exception {
  const InvalidKeyMoneyLimit(this.field);
  final KeyMoneyField field;
}
