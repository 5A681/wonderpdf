package main

import (
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/jung-kurt/gofpdf"
)

const (
	uploadDir = "./uploads"
	staticDir = "./static"
)

type PDFInfo struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Path string `json:"path"`
}

func main() {
	os.MkdirAll(uploadDir, 0755)
	os.MkdirAll(staticDir, 0755)

	app := fiber.New(fiber.Config{
		BodyLimit: 100 * 1024 * 1024,
	})

	app.Use(cors.New())
	app.Use(logger.New())
	app.Static("/uploads", uploadDir)

	app.Get("/", indexHandler)
	app.Post("/upload", uploadPDFHandler)
	app.Get("/list", listPDFsHandler)
	app.Get("/pdf/:filename", viewPDFHandler)
	app.Delete("/pdf/:filename", deletePDFHandler)
	app.Post("/edit/text", addTextToPDFHandler)
	app.Get("/download/:filename", downloadPDFHandler)

	log.Println("Server starting on :8080")
	log.Fatal(app.Listen(":8080"))
}

func indexHandler(c *fiber.Ctx) error {
	html := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>WonderPDF - PDF Editor</title>
    <link href="https://cdn.jsdelivr.net/npm/bootstrap@5.1.3/dist/css/bootstrap.min.css" rel="stylesheet">
    <script src="https://unpkg.com/htmx.org@1.9.10"></script>
    <script src="https://cdnjs.cloudflare.com/ajax/libs/pdf.js/3.11.174/pdf.min.js"></script>
    <style>
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; 
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
        }
        .container { 
            max-width: 1200px; 
            margin-top: 2rem; 
        }
        .card { 
            border: none; 
            box-shadow: 0 10px 30px rgba(0,0,0,0.2); 
            border-radius: 15px;
        }
        .card-header {
            background: linear-gradient(45deg, #667eea, #764ba2);
            color: white;
            border-radius: 15px 15px 0 0 !important;
            padding: 1.5rem;
        }
        .btn-primary { 
            background: linear-gradient(45deg, #667eea, #764ba2); 
            border: none; 
            border-radius: 8px;
            padding: 0.75rem 1.5rem;
            font-weight: 600;
        }
        .btn-primary:hover { 
            background: linear-gradient(45deg, #5a67d8, #6b46c1); 
            transform: translateY(-2px);
            box-shadow: 0 5px 15px rgba(0,0,0,0.2);
        }
        .btn-success {
            background: linear-gradient(45deg, #10b981, #059669);
            border: none;
            border-radius: 8px;
            padding: 0.75rem 1.5rem;
            font-weight: 600;
        }
        .btn-success:hover {
            background: linear-gradient(45deg, #059669, #047857);
            transform: translateY(-2px);
            box-shadow: 0 5px 15px rgba(0,0,0,0.2);
        }
        .btn-danger { 
            background: linear-gradient(45deg, #ef4444, #dc2626); 
            border: none; 
            border-radius: 8px;
            padding: 0.5rem 1rem;
        }
        .btn-danger:hover { 
            background: linear-gradient(45deg, #dc2626, #b91c1c); 
            transform: translateY(-2px);
        }
        .btn-secondary {
            background: linear-gradient(45deg, #6b7280, #4b5563);
            border: none;
            border-radius: 8px;
            padding: 0.75rem 1.5rem;
            font-weight: 600;
        }
        .btn-secondary:hover {
            background: linear-gradient(45deg, #4b5563, #374151);
            transform: translateY(-2px);
        }
        .pdf-list { 
            background-color: #f8f9fa; 
            border-radius: 10px; 
            padding: 1.5rem; 
            margin-top: 1rem; 
        }
        .pdf-item { 
            background: white; 
            padding: 1rem; 
            margin: 0.5rem 0; 
            border-radius: 8px; 
            box-shadow: 0 2px 10px rgba(0,0,0,0.1); 
            display: flex; 
            justify-content: space-between; 
            align-items: center;
            transition: all 0.3s ease;
        }
        .pdf-item:hover { 
            transform: translateY(-2px); 
            box-shadow: 0 5px 20px rgba(0,0,0,0.15); 
        }
        .pdf-viewer {
            background: white;
            border-radius: 10px;
            padding: 2rem;
            margin-top: 2rem;
            box-shadow: 0 10px 30px rgba(0,0,0,0.1);
        }
        .edit-controls {
            background: #f8f9fa;
            border-radius: 10px;
            padding: 1.5rem;
            margin: 1rem 0;
            border: 2px dashed #dee2e6;
        }
        .upload-area {
            border: 2px dashed #dee2e6;
            border-radius: 10px;
            padding: 2rem;
            text-align: center;
            background: #f8f9fa;
            transition: all 0.3s ease;
        }
        .upload-area:hover {
            border-color: #667eea;
            background: #e0e7ff;
        }
        #pdf-canvas {
            border: 1px solid #ddd;
            border-radius: 8px;
            max-width: 100%;
            cursor: crosshair;
        }
        .coordinates-display {
            background: #e3f2fd;
            padding: 0.5rem 1rem;
            border-radius: 5px;
            font-family: monospace;
            margin: 0.5rem 0;
        }
        .text-overlay-form {
            background: #f0f9ff;
            border: 1px solid #bae6fd;
            border-radius: 8px;
            padding: 1rem;
            margin: 1rem 0;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="row">
            <div class="col-12">
                <div class="card">
                    <div class="card-header text-center">
                        <h1 class="mb-0">
                            <i class="fas fa-file-pdf"></i> WonderPDF Editor
                        </h1>
                        <p class="mb-0 mt-2">Upload, view, and edit PDF files with click-to-add-text functionality</p>
                    </div>
                    <div class="card-body">
                        <!-- Upload Section -->
                        <div class="upload-area">
                            <h3>📁 Upload PDF</h3>
                            <form hx-post="/upload" hx-target="#upload-result" hx-trigger="submit" enctype="multipart/form-data">
                                <div class="mb-3">
                                    <input type="file" class="form-control" name="pdf" accept=".pdf" required>
                                </div>
                                <button type="submit" class="btn btn-primary">
                                    📤 Upload PDF
                                </button>
                            </form>
                            <div id="upload-result" class="mt-3"></div>
                        </div>

                        <!-- PDF List Section -->
                        <div class="pdf-list">
                            <h3>📋 Your PDFs</h3>
                            <button class="btn btn-secondary" hx-get="/list" hx-target="#pdf-list" hx-trigger="click">
                                🔄 Refresh List
                            </button>
                            <div id="pdf-list" hx-get="/list" hx-trigger="load">
                                Loading PDFs...
                            </div>
                        </div>

                        <!-- PDF Viewer and Editor -->
                        <div id="pdf-viewer" class="pdf-viewer" style="display: none;">
                            <h3>📖 PDF Viewer & Editor</h3>
                            
                            <!-- Edit Controls -->
                            <div class="edit-controls">
                                <h4>✏️ Click-to-Add Text</h4>
                                <p class="text-muted">First click "Enable Click Mode", then click anywhere on the PDF to add text at that position.</p>
                                
                                <div class="row">
                                    <div class="col-md-6">
                                        <button id="enable-click-btn" class="btn btn-secondary mb-3" onclick="toggleClickMode()">
                                            🎯 Enable Click Mode
                                        </button>
                                    </div>
                                    <div class="col-md-6">
                                        <button id="save-pdf-btn" class="btn btn-success mb-3" onclick="savePDF()" style="display: none;">
                                            💾 Save Edited PDF
                                        </button>
                                    </div>
                                </div>

                                <div id="click-coordinates" class="coordinates-display" style="display: none;">
                                    Click position: <span id="coord-display">None</span>
                                </div>

                                <!-- Text input form (shown after clicking) -->
                                <div id="text-input-form" class="text-overlay-form" style="display: none;">
                                    <form hx-post="/edit/text" hx-target="#edit-result" hx-trigger="submit">
                                        <input type="hidden" id="hidden-filename" name="filename">
                                        <input type="hidden" id="hidden-x" name="x">
                                        <input type="hidden" id="hidden-y" name="y">
                                        <input type="hidden" id="hidden-page" name="page" value="1">
                                        
                                        <div class="mb-3">
                                            <label class="form-label">Text to add:</label>
                                            <input type="text" class="form-control" id="text-input" name="text" required placeholder="Enter text to add to PDF">
                                        </div>
                                        
                                        <button type="submit" id="add-text-btn" class="btn btn-primary">
                                            ➕ Add Text at Position
                                        </button>
                                        <button type="button" class="btn btn-secondary ms-2" onclick="cancelTextInput()">
                                            ❌ Cancel
                                        </button>
                                    </form>
                                </div>

                                <div id="edit-result" class="mt-3"></div>
                            </div>

                            <!-- PDF Display -->
                            <div id="pdf-display">
                                <canvas id="pdf-canvas"></canvas>
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    </div>

    <script>
        let currentPDF = null;
        let currentFilename = null;
        let canvasClickEnabled = false;
        let editedFiles = []; // Track edited files

        // Global variables for PDF.js
        pdfjsLib.GlobalWorkerOptions.workerSrc = 'https://cdnjs.cloudflare.com/ajax/libs/pdf.js/3.11.174/pdf.worker.min.js';

        // Handle PDF list updates
        document.body.addEventListener('htmx:afterSwap', function(event) {
            if (event.target.id === 'pdf-list') {
                // Add click handlers to PDF items
                document.querySelectorAll('.pdf-item').forEach(item => {
                    item.addEventListener('click', function() {
                        const filename = this.dataset.filename;
                        if (filename) {
                            loadPDF(filename);
                        }
                    });
                });
            }
        });

        function setupCanvasClickHandler() {
            const canvas = document.getElementById('pdf-canvas');
            if (canvas && canvasClickEnabled) {
                canvas.removeEventListener('click', handleCanvasClick);
                canvas.addEventListener('click', handleCanvasClick);
            }
        }

        function handleCanvasClick(event) {
            if (!canvasClickEnabled || !currentPDF) return;

            const canvas = event.target;
            const rect = canvas.getBoundingClientRect();
            
            const x = Math.round(event.clientX - rect.left);
            const y = Math.round(event.clientY - rect.top);
            
            const scaleX = canvas.width / rect.width;
            const scaleY = canvas.height / rect.height;
            
            const pdfX = Math.round(x * scaleX);
            const pdfY = Math.round(y * scaleY);

            const coordDisplay = document.getElementById('coord-display');
            const coordDiv = document.getElementById('click-coordinates');
            coordDisplay.textContent = '(' + pdfX + ', ' + pdfY + ')';
            coordDiv.style.display = 'block';

            const textForm = document.getElementById('text-input-form');
            const hiddenX = document.getElementById('hidden-x');
            const hiddenY = document.getElementById('hidden-y');
            const hiddenFilename = document.getElementById('hidden-filename');
            
            hiddenX.value = pdfX;
            hiddenY.value = pdfY;
            hiddenFilename.value = currentFilename;
            textForm.style.display = 'block';

            const textInput = document.getElementById('text-input');
            textInput.focus();
        }

        function toggleClickMode() {
            const btn = document.getElementById('enable-click-btn');
            canvasClickEnabled = !canvasClickEnabled;
            
            if (canvasClickEnabled) {
                btn.textContent = '🎯 Click Mode: ON';
                btn.classList.remove('btn-secondary');
                btn.classList.add('btn-success');
                setupCanvasClickHandler();
            } else {
                btn.textContent = '🎯 Enable Click Mode';
                btn.classList.remove('btn-success');
                btn.classList.add('btn-secondary');
                document.getElementById('text-input-form').style.display = 'none';
                document.getElementById('click-coordinates').style.display = 'none';
            }
        }

        function cancelTextInput() {
            document.getElementById('text-input-form').style.display = 'none';
            document.getElementById('click-coordinates').style.display = 'none';
            document.getElementById('text-input').value = '';
        }

        function loadPDF(filename) {
            currentFilename = filename;
            document.getElementById('pdf-viewer').style.display = 'block';
            
            const saveBtn = document.getElementById('save-pdf-btn');
            if (editedFiles.includes(filename)) {
                saveBtn.style.display = 'inline-block';
            } else {
                saveBtn.style.display = 'none';
            }

            const url = '/uploads/' + encodeURIComponent(filename);
            
            pdfjsLib.getDocument(url).promise.then(function(pdf) {
                currentPDF = pdf;
                
                pdf.getPage(1).then(function(page) {
                    const canvas = document.getElementById('pdf-canvas');
                    const context = canvas.getContext('2d');
                    
                    const viewport = page.getViewport({scale: 1.5});
                    canvas.height = viewport.height;
                    canvas.width = viewport.width;
                    
                    const renderContext = {
                        canvasContext: context,
                        viewport: viewport
                    };
                    
                    page.render(renderContext).promise.then(function() {
						setupCanvasClickHandler();
					});
                });
            }).catch(function(error) {
                console.error('Error loading PDF:', error);
                alert('Error loading PDF: ' + error.message);
            });
        }

        function savePDF() {
            if (!currentFilename) {
                alert('No PDF selected');
                return;
            }
            
            const downloadUrl = '/download/' + encodeURIComponent(currentFilename);
            const a = document.createElement('a');
            a.href = downloadUrl;
            a.download = 'edited_' + currentFilename;
            document.body.appendChild(a);
            a.click();
            document.body.removeChild(a);
        }

        // Handle successful text addition
        document.body.addEventListener('htmx:afterSwap', function(event) {
            if (event.target.id === 'edit-result') {
                const result = event.target.textContent;
                if (result.includes('✅')) {
                    cancelTextInput();
                    
                    if (!editedFiles.includes(currentFilename)) {
                        editedFiles.push(currentFilename);
                        document.getElementById('save-pdf-btn').style.display = 'inline-block';
                    }
                }
            }
        });
    </script>
</body>
</html>`
	return c.Type("html").SendString(html)
}

func uploadPDFHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("pdf")
	if err != nil {
		return c.Status(400).SendString("Error uploading file")
	}

	if !strings.HasSuffix(strings.ToLower(file.Filename), ".pdf") {
		return c.Status(400).SendString("Only PDF files are allowed")
	}

	err = c.SaveFile(file, filepath.Join(uploadDir, file.Filename))
	if err != nil {
		return c.Status(500).SendString("Error saving file")
	}

	return c.SendString(fmt.Sprintf("✅ PDF '%s' uploaded successfully!", file.Filename))
}

func listPDFsHandler(c *fiber.Ctx) error {
	files, err := os.ReadDir(uploadDir)
	if err != nil {
		return c.SendString("No PDFs found")
	}

	var pdfFiles []PDFInfo
	for _, file := range files {
		if strings.HasSuffix(strings.ToLower(file.Name()), ".pdf") {
			info, _ := file.Info()
			pdfFiles = append(pdfFiles, PDFInfo{
				Name: file.Name(),
				Size: info.Size(),
				Path: filepath.Join(uploadDir, file.Name()),
			})
		}
	}

	if len(pdfFiles) == 0 {
		return c.SendString("<p class='text-muted'>No PDF files found. Upload some PDFs to get started!</p>")
	}

	html := ""
	for _, pdf := range pdfFiles {
		sizeKB := pdf.Size / 1024
		html += fmt.Sprintf(`
			<div class="pdf-item" data-filename="%s" style="cursor: pointer;">
				<div>
					<strong>📄 %s</strong><br>
					<small class="text-muted">Size: %d KB</small>
				</div>
				<div>
					<button class="btn btn-sm btn-danger" 
						hx-delete="/pdf/%s" 
						hx-target="#pdf-list" 
						hx-confirm="Are you sure you want to delete this PDF?"
						onclick="event.stopPropagation()">
						🗑️ Delete
					</button>
				</div>
			</div>
		`, url.QueryEscape(pdf.Name), pdf.Name, sizeKB, url.QueryEscape(pdf.Name))
	}

	return c.SendString(html)
}

func viewPDFHandler(c *fiber.Ctx) error {
	filename, err := url.QueryUnescape(c.Params("filename"))
	if err != nil {
		return c.Status(400).SendString("Invalid filename")
	}

	filePath := filepath.Join(uploadDir, filename)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(404).SendString("PDF not found")
	}

	return c.SendFile(filePath)
}

func deletePDFHandler(c *fiber.Ctx) error {
	filename, err := url.QueryUnescape(c.Params("filename"))
	if err != nil {
		return c.Status(400).SendString("Invalid filename")
	}

	filePath := filepath.Join(uploadDir, filename)
	err = os.Remove(filePath)
	if err != nil {
		return c.Status(500).SendString("Error deleting file")
	}

	editedPath := filepath.Join(uploadDir, "edited_"+filename)
	os.Remove(editedPath)

	return listPDFsHandler(c)
}

func addTextToPDFHandler(c *fiber.Ctx) error {
	filename := c.FormValue("filename")
	text := c.FormValue("text")
	x, _ := strconv.Atoi(c.FormValue("x"))
	y, _ := strconv.Atoi(c.FormValue("y"))
	page, _ := strconv.Atoi(c.FormValue("page"))

	if filename == "" || text == "" {
		return c.Status(400).SendString("Missing required fields")
	}

	if page < 1 {
		page = 1
	}

	originalPath := filepath.Join(uploadDir, filename)
	if _, err := os.Stat(originalPath); os.IsNotExist(err) {
		return c.Status(404).SendString("Original PDF not found")
	}

	newFilename := "edited_" + filename
	newPath := filepath.Join(uploadDir, newFilename)

	return createSimpleTextPDF(newPath, text, x, y, filename, c)
}

func createSimpleTextPDF(outputPath, text string, x, y int, originalFilename string, c *fiber.Ctx) error {
	pdf := gofpdf.New("P", "pt", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 16)

	pageWidth, pageHeight := pdf.GetPageSize()

	posX := float64(x)
	posY := float64(y)

	if posX < 0 {
		posX = 50
	}
	if posY < 0 {
		posY = 50
	}
	if posX > pageWidth-100 {
		posX = pageWidth - 100
	}
	if posY > pageHeight-50 {
		posY = pageHeight - 50
	}

	pdf.Text(posX, posY, text)

	pdf.SetFont("Arial", "", 10)
	pdf.Text(50, pageHeight-30, fmt.Sprintf("Text added to: %s at position (%.0f, %.0f)", originalFilename, posX, posY))

	err := pdf.OutputFileAndClose(outputPath)
	if err != nil {
		return c.SendString(fmt.Sprintf("Error creating text overlay PDF: %v", err))
	}
	return c.SendString(fmt.Sprintf("✅ Text '%s' added! Download edited PDF using the save button.", text))
}

func downloadPDFHandler(c *fiber.Ctx) error {
	filename, err := url.QueryUnescape(c.Params("filename"))
	if err != nil {
		return c.Status(400).SendString("Invalid filename")
	}

	editedFilename := "edited_" + filename
	editedPath := filepath.Join(uploadDir, editedFilename)

	if _, err := os.Stat(editedPath); err == nil {
		c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", editedFilename))
		return c.SendFile(editedPath)
	}

	originalPath := filepath.Join(uploadDir, filename)
	if _, err := os.Stat(originalPath); os.IsNotExist(err) {
		return c.Status(404).SendString("PDF not found")
	}

	c.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	return c.SendFile(originalPath)
}
