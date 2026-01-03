// Toggle sidebar
document.getElementById('sidebarCollapse').addEventListener('click', function () {
    document.getElementById('sidebar').classList.toggle('active');
});

$('.prompt-card').hover(
    function () { // Add the class on mouse enter
        $(this).addClass('border-primary');
    },
    function () { // Remove the class on mouse leave
        $(this).removeClass('border-primary');
    }
);

function updateFilters() {
    const $tagContainer = $('#tagContainer');
    const $activeFiltersWrapper = $('#active-filters');
    const searchQuery = $('#search-box').val().toLowerCase();
    let totalCount = 0;

    $tagContainer.empty();

    // 1. Gather active filter values from inputs
    const activeFilters = {
        models: $('input[name="filter-model"]:checked').map(function() { return String($(this).val()); }).get(),
        categories: $('input[name="filter-category"]:checked').map(function() { return String($(this).val()); }).get(),
        type: $('select[name="filter-type"]').val()
    };

    // 2. Update Sidebar Counters & UI Tags
    $('#filter-model-count').toggleClass('d-none', activeFilters.models.length === 0).text(activeFilters.models.length);
    activeFilters.models.forEach(id => {
        const label = $(`input[id="model-${id}"]`).next('label').text().trim();
        addTag(id, label, 'filter-model', 'bg-primary');
        totalCount++;
    });

    $('#filter-category-count').toggleClass('d-none', activeFilters.categories.length === 0).text(activeFilters.categories.length);
    activeFilters.categories.forEach(id => {
        const label = $(`input[id="tag-${id}"]`).next('label').text().trim();
        addTag(id, label, 'filter-category', 'bg-success');
        totalCount++;
    });

    if (activeFilters.type && activeFilters.type !== 'Select type' && activeFilters.type !== '') {
        const label = $('select[name="filter-type"] option:selected').text().trim();
        addTag(activeFilters.type, label, 'filter-type', 'bg-info', 'Type: ');
        totalCount++;
    }

    // 3. Filter the actual cards
    $('.prompt-card').each(function() {
        const $card = $(this);
        
        // Data from card
        const cardModelIds = $card.find('[data-model-id]').map(function() { return String($(this).data('model-id')); }).get();
        const cardTagIds = $card.find('[data-tag-id]').map(function() { return String($(this).data('tag-id')); }).get();
        const cardTypeText = $card.find('[data-type-id]').text().trim();
        const title = $card.find('.card-title').text().toLowerCase();
        const content = $card.find('.card-text').text().toLowerCase();

        // Matching Logic
        const modelMatch = activeFilters.models.length === 0 || activeFilters.models.some(id => cardModelIds.includes(id));
        const categoryMatch = activeFilters.categories.length === 0 || activeFilters.categories.some(id => cardTagIds.includes(id));
        const typeMatch = (activeFilters.type === 'Select type' || activeFilters.type === '') || cardTypeText === $('select[name="filter-type"] option:selected').text().trim();
        const searchMatch = title.includes(searchQuery) || content.includes(searchQuery);

        // Result: Card must pass ALL groups (AND logic)
        // $card.toggle(modelMatch && categoryMatch && typeMatch && searchMatch);

        // NEW METHOD
        const shouldShow = modelMatch && categoryMatch && typeMatch && searchMatch;

        // Use d-none class instead of toggle()
        $card.toggleClass('d-none', !shouldShow);
    });

    function addTag(val, text, name, color, prefix = "") {
        const tagHtml = `
            <span class="badge ${color} d-flex align-items-center rounded-pill gap-2 animate__animated animate__fadeIn" 
                  data-val="${val}" data-name="${name}">
                ${prefix}${text}
                <i class="bi bi-x-circle-fill remove-tag" style="cursor:pointer; font-size: 0.8rem;"></i>
            </span>`;
        $tagContainer.append(tagHtml);
    }

    $activeFiltersWrapper.toggleClass('d-none', totalCount === 0);
    updateResultsCount();
}

/**
 * Helper to update the visible count after filtering
 */
function updateResultsCount() {
    const visibleCards = $('.prompt-card').not('.d-none').length;
    const totalCards = $('.prompt-card').length;
    
    // Update the text counter
    $('#prompts-count').text(`Showing ${visibleCards} of ${totalCards} prompts`);

    // Toggle the "No results" message
    if (visibleCards === 0 && totalCards > 0) {
        $('#no-results').removeClass('d-none');
        $('#prompt-container').addClass('d-none');
    } else {
        $('#no-results').addClass('d-none');
        $('#prompt-container').removeClass('d-none');
    }
}

// Event Listeners
$('input[name="filter-model"], input[name="filter-category"], select[name="filter-type"]').on('change', updateFilters);

$('.reset-filters').on('click', function(e) {
    e.preventDefault();
    /*const $form = $(this).closest('form');
    if ($form.length) {
        $form[0].reset(); // Resets checkboxes and select
    }*/
    $('#filter-form').trigger('reset');
    updateFilters(); // This will show all cards and clear UI tags/counters
});

// Remove tag logic
$(document).on('click', '.remove-tag', function() {
    const $parentBadge = $(this).closest('.badge');
    const valToRemove = $parentBadge.data('val');
    const groupName = $parentBadge.data('name');
    const $el = $(`[name="${groupName}"]`);

    if ($el.is('select')) {
        $el.prop('selectedIndex', 0).trigger('change');
    } else {
        $(`input[name="${groupName}"][value="${valToRemove}"]`).prop('checked', false).trigger('change');
    }
});

$(document).on('click', '.btn-copy', function(e) {
    // 1. Critical: Stop the event from reaching the card
    e.preventDefault();
    e.stopPropagation();
    e.stopImmediatePropagation();

    const $btn = $(this);
    
    // 2. Target the specific text in the current card
    const rawText = $(this).closest('.card-body').find('.card-text').text();
    
    // Clean up: 
    // 1. Replace newlines/tabs/multiple spaces with a single space
    // 2. Trim whitespace from the very start and end
    const textToCopy = rawText.replace(/\s+/g, ' ').trim();

    // 3. Copy to Clipboard
    navigator.clipboard.writeText(textToCopy).then(() => {
        // 4. UI Feedback
        const $icon = $btn.find('i');
        const originalClass = $icon.attr('class');
        
        $icon.attr('class', 'bi bi-check2 text-success m-0');
        $btn.addClass('border-success');

        setTimeout(() => {
            $icon.attr('class', originalClass);
            $btn.removeClass('border-success');
        }, 1500);
    });
});

// 1. When any Trash icon is clicked
$(document).on('click', '[data-bs-target="#removeModal"]', function() {
    // Get the ID from the card
    const promptId = $(this).closest('.card').data('prompt-id');
    
    // Store that ID directly on the Modal's Confirm button
    $('#confirmDelete').data('id-to-delete', promptId);
});

// 2. When the "Yes, Remove it" button in the modal is clicked
$('#confirmDelete').on('click', function() {
    // Retrieve the ID we stored earlier
    const id = $(this).data('id-to-delete');
    const card = $(`.card[data-prompt-id="${id}"]`);

    if (id != null) {
        // --- AJAX SECTION ---
        // Replace with your actual API endpoint
        $.ajax({
            url: `/api/prompts/${id}`, 
            method: 'DELETE',
            data: { prompt_id: id },
            success: function(response) {
                // Remove from UI only if backend confirms success
                card.fadeOut(400, function() {
                    $(this).remove();
                });
            },
            error: function(err) {
                alert("Error deleting the prompt. Please try again.");
            },
            complete: function() {
                // Hide modal and clear the stored ID
                $('#removeModal').modal('hide');
                $('#confirmDelete').removeData('id-to-delete');
            }
        });
        // --- END AJAX SECTION ---
        
        /* NOTE: If you don't have a backend yet, move the $card.fadeOut 
           logic outside of the AJAX success block to test the UI.
        */
    }
});

$('#DetailsModal').on('show.bs.modal', function (event) {
    const $trigger = $(event.relatedTarget); 
    const $card = $trigger.closest('.card');
    const $modal = $(this);

    // Scrape Data
    const title = $card.find('.card-title').text().trim();
    const typeBadge = $card.find('.card-subtitle').html();
    const rawPrompt = $card.find('.card-text').text();
    const modelList = $card.find('ul').eq(0).html();
    const tagList = $card.find('ul').eq(1).html();
    const imgSrc = $card.find('img').attr('src');

    // Clean Text (Regex for whitespace)
    const cleanPrompt = rawPrompt.replace(/\s+/g, ' ').trim();

    // Populate Modal
    $modal.find('#modalTitle').text(title);
    $modal.find('#modalType').html(typeBadge);
    $modal.find('#modalBodyText').text(cleanPrompt);
    $modal.find('#modalModels').html(`<ul class="d-inline-flex list-unstyled gap-1 mb-0">${modelList}</ul>`);
    $modal.find('#modalTags').html(`<ul class="d-inline-flex list-unstyled gap-1 mb-0">${tagList}</ul>`);

    // Handle Image Preview
    if (imgSrc) {
        $modal.find('#modalImageContainer').removeClass('d-none');
        $modal.find('#modalImagePreview').attr('src', imgSrc);
    } else {
        $modal.find('#modalImageContainer').addClass('d-none');
    }
});

// Modal Copy Button Logic
$(document).on('click', '#modalCopyBtn', function() {
    const text = $('#modalBodyText').text();
    const $btn = $(this);
    navigator.clipboard.writeText(text).then(() => {
        const original = $btn.html();
        $btn.html('<i class="bi bi-check2"></i> Copied!').addClass('text-success');
        setTimeout(() => $btn.html(original).removeClass('text-success'), 2000);
    });
});

// --- MODIFIED: POPULATE EDIT MODAL ---
// We now use data attributes for IDs to ensure we send Numbers to Go
$('#EditModal').on('show.bs.modal', function (event) {
    const $card = $(event.relatedTarget).closest('.card');
    const $modal = $(this);

    const id = $card.data('prompt-id');
    const title = $card.find('.card-title').text().trim();
    const cleanPrompt = $card.find('.card-text').text().replace(/\s+/g, ' ').trim();
    const imgSrc = $card.find('img').attr('src');
    
    // Grab the actual Type ID from a data attribute if you added it to the badge
    const typeId = $card.find('.badge[data-type-id]').data('type-id');

    $modal.find('#editPromptId').val(id);
    $modal.find('#editTitle').val(title);
    $modal.find('#editText').val(cleanPrompt);
    $modal.find('#editType').val(typeId);
    
    if (imgSrc) {
        $modal.find('#editImagePreviewContainer').removeClass('d-none');
        $modal.find('#editImagePreview').attr('src', imgSrc);
    } else {
        $modal.find('#editImagePreviewContainer').addClass('d-none');
    }

    // Sync Checkboxes using IDs instead of Text
    $modal.find('input[type="checkbox"]').prop('checked', false);
    $card.find('.badge[data-model-id]').each(function() {
        const id = $(this).data('model-id');
        $modal.find(`#edit-model-${id}`).prop('checked', true);
    });
    $card.find('.badge[data-tag-id]').each(function() {
        const id = $(this).data('tag-id');
        $modal.find(`#edit-tag-${id}`).prop('checked', true);
    });
});

// 2. Handle File Upload Preview
$('#editImageUpload').on('change', function() {
    const file = this.files[0];
    if (file) {
        const reader = new FileReader();
        reader.onload = function(e) {
            $('#editImagePreviewContainer').removeClass('d-none');
            $('#editImagePreview').attr('src', e.target.result);
        }
        reader.readAsDataURL(file);
    }
});

// --- MODIFIED: SAVE CHANGES (AJAX) ---
$('#saveEditBtn').on('click', function() {
    const $btn = $(this);
    const id = $('#editPromptId').val();
    const formData = new FormData();

    // Field names here MUST match your Go struct JSON tags
    formData.append('id', id);
    formData.append('title', $('#editTitle').val());
    formData.append('content', $('#editText').val());
    formData.append('type_id', $('#editType').val()); // Matches Go struct
    
    const imageFile = $('#editImageUpload')[0].files[0];
    if (imageFile) formData.append('image', imageFile);

    // Send as arrays for Go's slice types
    getCheckedValues('#editModelsContainer').forEach(v => formData.append('model_ids', v));
    getCheckedValues('#editCategoriesContainer').forEach(v => formData.append('tag_ids', v));

    $btn.prop('disabled', true).html('<span class="spinner-border spinner-border-sm"></span> Saving...');

    $.ajax({
        url: '/api/prompts/' + id, // Standard REST path
        method: 'PUT',             // Changed to PUT for updates
        data: formData,
        processData: false,
        contentType: false,
        success: function(response) {
            // Success feedback
            location.reload(); // Simplest way to ensure R2 image & D1 tags sync
        },
        error: function(err) {
            alert("Update failed: " + (err.responseJSON?.error || "Unknown error"));
        },
        complete: function() {
            $btn.prop('disabled', false).html('<i class="bi bi-floppy"></i> Save Changes');
        }
    });
});

// Prevent action buttons from opening the DetailsModal
$(document).on('click', '.btn-copy, .btn-hover-warning, .btn-hover-danger', function(e) {
    e.stopPropagation();
});

// Helper to grab values from checkboxes
function getCheckedValues(containerId) {
    let values = [];
    $(`${containerId} input:checked`).each(function() {
        values.push($(this).val());
    });
    return values;
}

$(document).on('click', '[data-bs-target="#EditModal"]', function(e) {
    e.stopPropagation();
});

// 1. Live Preview for New Image
$('#addImageUpload').on('change', function() {
    const file = this.files[0];
    if (file) {
        const reader = new FileReader();
        reader.onload = function(e) {
            $('#addImagePreviewContainer').removeClass('d-none');
            $('#addImagePreview').attr('src', e.target.result);
        }
        reader.readAsDataURL(file);
    }
});

// --- MODIFIED: SAVE NEW PROMPT ---
$('#saveNewPromptBtn').on('click', function() {
    const $btn = $(this);
    const formData = new FormData();

    formData.append('title', $('#addTitle').val());
    formData.append('content', $('#addText').val());
    formData.append('type_id', $('#addType').val());
    
    const imageFile = $('#addImageUpload')[0].files[0];
    if (imageFile) formData.append('image', imageFile);

    getCheckedValues('#addModelsContainer').forEach(v => formData.append('model_ids', v));
    getCheckedValues('#addCategoriesContainer').forEach(v => formData.append('tag_ids', v));

    $btn.prop('disabled', true).html('<span class="spinner-border spinner-border-sm"></span> Creating...');

    $.ajax({
        url: '/api/prompts', 
        method: 'POST',
        data: formData,
        processData: false,
        contentType: false,
        success: function(response) {
            location.reload(); 
        },
        error: function(err) {
            alert("Creation failed. Ensure all required fields are filled.");
        },
        complete: function() {
            $btn.prop('disabled', false).html('<i class="bi bi-cloud-arrow-up"></i> Create Prompt');
        }
    });
});

// 3. Clear form when modal closes so it's fresh for next time
$('#AddModal').on('hidden.bs.modal', function () {
    $('#addPromptForm')[0].reset();
    $('#addImagePreviewContainer').addClass('d-none');
    $('#addImagePreview').attr('src', '');
});

// --- NEW: LIVE SEARCH FILTERING ---
$('#search-box').on('keyup', function() {
    const value = $(this).val().toLowerCase();
    $('#prompt-container .prompt-card').filter(function() {
        const title = $(this).find('.card-title').text().toLowerCase();
        const content = $(this).find('.card-text').text().toLowerCase();
        $(this).toggle(title.indexOf(value) > -1 || content.indexOf(value) > -1);
    });
    updateFilters();
});

// Theme Switch
(() => {
  'use strict'

  const getStoredTheme = () => localStorage.getItem('theme')
  const setStoredTheme = theme => localStorage.setItem('theme', theme)

  const getPreferredTheme = () => {
    const storedTheme = getStoredTheme()
    if (storedTheme) {
      return storedTheme
    }

    return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'
  }

  const setTheme = theme => {
    if (theme === 'auto') {
      document.documentElement.setAttribute('data-bs-theme', (window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'))
    } else {
      document.documentElement.setAttribute('data-bs-theme', theme)
    }
  }

  setTheme(getPreferredTheme())

  const showActiveTheme = (theme, focus = false) => {
    const themeSwitcher = document.querySelector('#bd-theme')

    if (!themeSwitcher) {
      return
    }

    const themeSwitcherText = document.querySelector('#bd-theme-text')
    const activeThemeIcon = document.querySelector('.theme-icon-active use')
    const btnToActive = document.querySelector(`[data-bs-theme-value="${theme}"]`)
    const svgOfActiveBtn = btnToActive.querySelector('svg use').getAttribute('href')

    document.querySelectorAll('[data-bs-theme-value]').forEach(element => {
      element.classList.remove('active')
      element.setAttribute('aria-pressed', 'false')
    })

    btnToActive.classList.add('active')
    btnToActive.setAttribute('aria-pressed', 'true')
    activeThemeIcon.setAttribute('href', svgOfActiveBtn)
    const themeSwitcherLabel = `${themeSwitcherText.textContent} (${btnToActive.dataset.bsThemeValue})`
    themeSwitcher.setAttribute('aria-label', themeSwitcherLabel)

    if (focus) {
      themeSwitcher.focus()
    }
  }

  window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
    const storedTheme = getStoredTheme()
    if (storedTheme !== 'light' && storedTheme !== 'dark') {
      setTheme(getPreferredTheme())
    }
  })

  window.addEventListener('DOMContentLoaded', () => {
    showActiveTheme(getPreferredTheme())

    document.querySelectorAll('[data-bs-theme-value]')
      .forEach(toggle => {
        toggle.addEventListener('click', () => {
          const theme = toggle.getAttribute('data-bs-theme-value')
          setStoredTheme(theme)
          setTheme(theme)
          showActiveTheme(theme, true)
        })
      })
  })
})();