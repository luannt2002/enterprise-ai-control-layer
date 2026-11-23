-- Mở rộng của EAIS trên schema chat fork (01–05): thêm kênh mà dữ liệu app chat đời trước có nhưng schema gốc chưa nhận.
-- Từ bản fork này, EAIS sở hữu schema lab; tệp 01–05 giữ NGUYÊN từng byte như nguồn để so được, mọi thay đổi đặt ở tệp 1x.
-- Kênh mới chỉ để lưu lịch sử hội thoại; EAIS lab không gửi tin ra kênh nào.
ALTER TABLE provider_namespaces DROP CONSTRAINT provider_namespaces_provider_type_check;
ALTER TABLE provider_namespaces ADD CONSTRAINT provider_namespaces_provider_type_check CHECK(provider_type IN (
  'ZALO','MESSENGER','WHATSAPP','FAKE',
  'ZALO_OA','ZALO_MINIAPP','WEB','LINE','SHOPEE','TIKTOK_SHOP','KAKAOTALK'));
COMMENT ON COLUMN provider_namespaces.provider_type IS 'Provider: ZALO, MESSENGER, WHATSAPP, FAKE (schema gốc) và ZALO_OA, ZALO_MINIAPP, WEB, LINE, SHOPEE, TIKTOK_SHOP, KAKAOTALK (mở rộng lab EAIS, chỉ lưu lịch sử).';
