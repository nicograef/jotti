-- Löschschutz für Signaturaufträge und Störungsprotokoll: beide sind
-- aufbewahrungspflichtig (GoBD, AEAO zu § 146a, 1.14.1). UPDATE bleibt erlaubt,
-- der Signatur-Worker quittiert Aufträge und schließt Störungen.
--
-- Additiv: nur neue Trigger, keine Datenänderung.
BEGIN;

CREATE TRIGGER tse_signaturauftraege_no_delete
    BEFORE DELETE ON tse_signaturauftraege FOR EACH ROW
    EXECUTE FUNCTION prevent_table_mutation();

CREATE TRIGGER tse_signaturauftraege_no_truncate
    BEFORE TRUNCATE ON tse_signaturauftraege FOR EACH STATEMENT
    EXECUTE FUNCTION prevent_table_mutation();

CREATE TRIGGER tse_stoerungen_no_delete
    BEFORE DELETE ON tse_stoerungen FOR EACH ROW
    EXECUTE FUNCTION prevent_table_mutation();

CREATE TRIGGER tse_stoerungen_no_truncate
    BEFORE TRUNCATE ON tse_stoerungen FOR EACH STATEMENT
    EXECUTE FUNCTION prevent_table_mutation();

COMMIT;
