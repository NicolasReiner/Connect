import 'package:flutter/material.dart';

import '../../../../core/config/app_config.dart';
import '../../application/deal_controller.dart';

/// The amount and note entered in the offer sheet.
class OfferDraft {
  const OfferDraft({required this.amount, required this.note});

  final int amount;
  final String note;
}

/// Asks for a price in points; returns null when cancelled.
Future<OfferDraft?> showOfferSheet(
  BuildContext context, {
  required String title,
  int? balance,
}) {
  return showModalBottomSheet<OfferDraft>(
    context: context,
    isScrollControlled: true,
    builder: (context) => OfferSheet(title: title, balance: balance),
  );
}

class OfferSheet extends StatefulWidget {
  const OfferSheet({super.key, required this.title, this.balance});

  final String title;
  final int? balance;

  @override
  State<OfferSheet> createState() => _OfferSheetState();
}

class _OfferSheetState extends State<OfferSheet> {
  final _formKey = GlobalKey<FormState>();
  final _amount = TextEditingController();
  final _note = TextEditingController();

  @override
  void dispose() {
    _amount.dispose();
    _note.dispose();
    super.dispose();
  }

  void _submit() {
    if (!(_formKey.currentState?.validate() ?? false)) return;
    Navigator.of(
      context,
    ).pop(OfferDraft(amount: int.parse(_amount.text.trim()), note: _note.text));
  }

  @override
  Widget build(BuildContext context) {
    final balance = widget.balance;
    return Padding(
      padding: EdgeInsets.only(
        left: AppConfig.spaceMd,
        right: AppConfig.spaceMd,
        top: AppConfig.spaceMd,
        bottom: MediaQuery.of(context).viewInsets.bottom + AppConfig.spaceMd,
      ),
      child: Form(
        key: _formKey,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Text(widget.title, style: Theme.of(context).textTheme.titleMedium),
            if (balance != null) ...[
              const SizedBox(height: AppConfig.spaceXs),
              Text(
                '${AppConfig.pointsAvailable}: ${AppConfig.pointsAmount(balance)}',
                style: Theme.of(context).textTheme.bodySmall,
              ),
            ],
            const SizedBox(height: AppConfig.spaceMd),
            TextFormField(
              controller: _amount,
              autofocus: true,
              keyboardType: TextInputType.number,
              decoration: const InputDecoration(
                labelText: AppConfig.offerAmountLabel,
              ),
              validator: validateOfferAmount,
            ),
            const SizedBox(height: AppConfig.spaceSm),
            TextFormField(
              controller: _note,
              maxLines: 3,
              minLines: 1,
              decoration: const InputDecoration(
                labelText: AppConfig.offerNoteLabel,
              ),
              validator: validateOfferNote,
            ),
            const SizedBox(height: AppConfig.spaceMd),
            FilledButton(
              onPressed: _submit,
              child: const Text(AppConfig.offerSubmit),
            ),
          ],
        ),
      ),
    );
  }
}
