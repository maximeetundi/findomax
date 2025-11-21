export const useUpload = () => {
    const { apiFetch } = useApi()
    const config = useRuntimeConfig()

    const uploadFile = async (file: File, folder: 'images' | 'documents' = 'images'): Promise<string> => {
        try {
            // Step 1: Request presigned URL from backend
            const presignResponse = await apiFetch<{
                upload_url: string
                file_url: string
                filename: string
            }>('/uploads/presign', {
                method: 'POST',
                body: JSON.stringify({
                    filename: file.name,
                    content_type: file.type,
                    folder,
                }),
            })

            // Step 2: Upload file to MinIO using presigned URL
            const uploadResponse = await fetch(presignResponse.upload_url, {
                method: 'PUT',
                body: file,
                headers: {
                    'Content-Type': file.type,
                },
            })

            if (!uploadResponse.ok) {
                throw new Error('Failed to upload file to storage')
            }

            // Step 3: Return the public file URL
            return presignResponse.file_url
        } catch (error) {
            console.error('Upload error:', error)
            throw error
        }
    }

    const uploadMultipleFiles = async (
        files: FileList | File[],
        folder: 'images' | 'documents' = 'images'
    ): Promise<string[]> => {
        const filesArray = Array.from(files)
        const uploadPromises = filesArray.map((file) => uploadFile(file, folder))
        return await Promise.all(uploadPromises)
    }

    return {
        uploadFile,
        uploadMultipleFiles,
    }
}
