import { useEffect, useState } from 'react';
import { verificationsApi } from '../services/verificationsApi';
import { useToast } from '../context/ToastContext';
import { getErrorMessage } from '../utils/formatters';
import { Button } from './ui/Button';
import { Modal } from './ui/Modal';

export function ProofActions({ verification }) {
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const [preview, setPreview] = useState(null);

  useEffect(() => {
    return () => {
      if (preview?.objectUrl) {
        URL.revokeObjectURL(preview.objectUrl);
      }
    };
  }, [preview]);

  if (!verification?.proof_file && !verification?.proof_file_url) {
    return null;
  }

  const closePreview = () => {
    if (preview?.objectUrl) {
      URL.revokeObjectURL(preview.objectUrl);
    }
    setPreview(null);
  };

  const handlePreview = async () => {
    if (busy) return;
    setBusy(true);
    try {
      const { blob, contentType, filename } = await verificationsApi.fetchProofBlob(verification.id, false);
      const objectUrl = URL.createObjectURL(blob);
      setPreview({ objectUrl, contentType, filename });
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to load certificate proof preview.'));
    } finally {
      setBusy(false);
    }
  };

  const handleDownload = async () => {
    if (busy) return;
    setBusy(true);
    try {
      const { blob, filename } = await verificationsApi.fetchProofBlob(verification.id, true);
      const objectUrl = URL.createObjectURL(blob);
      const anchor = document.createElement('a');
      anchor.href = objectUrl;
      anchor.download = filename;
      document.body.appendChild(anchor);
      anchor.click();
      anchor.remove();
      window.setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
    } catch (err) {
      toast.error(getErrorMessage(err, 'Unable to download certificate proof.'));
    } finally {
      setBusy(false);
    }
  };

  const isImage = preview?.contentType?.startsWith('image/');
  const isPdf = preview?.contentType === 'application/pdf';

  return (
    <>
      <div className="mt-2 flex flex-wrap items-center gap-2">
        <span className="font-mono text-[11px] text-slate-600">
          Uploaded file: {verification.proof_file}
        </span>
        <Button type="button" size="sm" variant="secondary" loading={busy} onClick={handlePreview}>
          Preview Proof
        </Button>
        <Button type="button" size="sm" variant="ghost" disabled={busy} onClick={handleDownload}>
          Download
        </Button>
      </div>

      <Modal
        open={Boolean(preview)}
        onClose={closePreview}
        title={`Certificate Proof — ${preview?.filename || ''}`}
        maxWidth="max-w-3xl"
      >
        {preview && (
          <div className="space-y-4">
            {isImage ? (
              <div className="flex max-h-[70vh] justify-center overflow-auto rounded-xl border border-slate-200 bg-slate-50 p-2">
                <img
                  src={preview.objectUrl}
                  alt="Uploaded certificate proof"
                  className="max-h-[65vh] rounded-lg object-contain"
                />
              </div>
            ) : isPdf ? (
              <iframe
                title="Certificate Proof PDF"
                src={preview.objectUrl}
                className="h-[65vh] w-full rounded-xl border border-slate-200 bg-slate-50"
              />
            ) : (
              <p className="text-sm text-slate-600">
                Preview unavailable for this file type. Use the download button below.
              </p>
            )}
            <div className="flex justify-end gap-2">
              <Button variant="secondary" onClick={closePreview}>
                Close
              </Button>
              <Button onClick={handleDownload}>Download File</Button>
            </div>
          </div>
        )}
      </Modal>
    </>
  );
}
